package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/safoinme/palisade/pkg/analyze"
	"github.com/safoinme/palisade/pkg/audit"
	"github.com/safoinme/palisade/pkg/decide"
	"github.com/safoinme/palisade/pkg/models"
	"github.com/safoinme/palisade/pkg/signing"
	"github.com/safoinme/palisade/pkg/tool"
)

// planOrchestration runs the full plan pipeline: plan → analyze → policy → decide → audit.
func (s *Server) planOrchestration(ctx context.Context, selectedTool tool.Tool, workingDir string) (map[string]any, error) {
	toolName := string(selectedTool.Name())
	op := models.NewOperation(toolName, workingDir, "default")

	if err := op.TransitionTo(models.OperationStatusPlanning); err != nil {
		return nil, fmt.Errorf("internal error: %v", err)
	}

	planJSON, planFile, err := selectedTool.Plan(ctx, tool.PlanOptions{Dir: workingDir})
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("%s plan failed: %v", toolName, err)
	}
	op.PlanFile = planFile

	op.PlanHash = tool.ComputePlanHash(planJSON)

	if err := op.TransitionTo(models.OperationStatusPendingAnalysis); err != nil {
		return nil, fmt.Errorf("internal error: %v", err)
	}
	if err := op.TransitionTo(models.OperationStatusAnalyzing); err != nil {
		return nil, fmt.Errorf("internal error: %v", err)
	}

	// Parse and analyze
	normalizedPlan, err := selectedTool.ParsePlan(planJSON)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("failed to parse plan: %v", err)
	}
	if err := tool.ValidateNormalizedPlan(normalizedPlan); err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("invalid normalized plan: %v", err)
	}

	weights := s.resourceWeightsForTool(selectedTool.Name())
	blastReport := analyze.ComputeBlastRadiusFromNormalized(normalizedPlan, weights)
	op.BlastRadius = blastReport

	policyInput, err := tool.BuildPolicyInput(planJSON, selectedTool.Name(), normalizedPlan)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("building policy input: %v", err)
	}
	policyResults, err := s.policyEngine.Evaluate(policyInput, nil)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("policy evaluation failed: %v", err)
	}
	op.PolicyResults = policyResults

	if err := op.TransitionTo(models.OperationStatusPendingDecision); err != nil {
		return nil, fmt.Errorf("internal error: %v", err)
	}

	// Decision
	decision := decide.Evaluate(blastReport, policyResults, &s.cfg.BlastRadius, op.Workspace, &s.cfg.Approval)
	op.Decision = string(decision.Decision)

	switch decision.Decision {
	case decide.Allow:
		op.TransitionTo(models.OperationStatusApproved)
	case decide.Block:
		op.TransitionTo(models.OperationStatusDenied)
	case decide.Review:
		op.TransitionTo(models.OperationStatusPendingApproval)
	}

	// Persist
	if s.store != nil {
		s.store.SaveOperation(op)
		s.store.SavePlanJSON(op.ID, planJSON)
	}

	// Audit
	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanCompleted,
			OperationID: op.ID,
			Terraform: &models.TerraformInfo{
				Tool:      toolName,
				Dir:       workingDir,
				Workspace: op.Workspace,
				PlanHash:  op.PlanHash,
			},
			Analysis: &models.AnalysisInfo{BlastRadius: blastReport},
			Policy:   &models.PolicyInfo{Results: policyResults},
			Decision: &models.DecisionInfo{Decision: op.Decision, Reason: strings.Join(decision.Reasons, "; ")},
		}
		s.logger.Log(entry)
	}

	expiresAt := ""
	if decision.ApprovalRequired {
		expiresAt = time.Now().Add(s.cfg.Approval.TokenTTL.Duration).Format(time.RFC3339)
	}

	return map[string]any{
		"operation_id":      op.ID,
		"tool":              toolName,
		"plan_hash":         op.PlanHash,
		"blast_radius":      blastReport,
		"policy_results":    policyResults,
		"decision":          op.Decision,
		"approval_required": decision.ApprovalRequired,
		"remediation":       []any{},
		"protection_state":  models.ProtectionStatePartiallyProtected,
		"expires_at":        expiresAt,
	}, nil
}

// approveOrchestration handles the approval flow for any tool.
func (s *Server) approveOrchestration(opID, approver string) (map[string]any, error) {
	if s.store == nil {
		return nil, fmt.Errorf("audit store not configured")
	}

	op, err := s.store.LoadOperation(opID)
	if err != nil {
		return nil, fmt.Errorf("operation %q not found: %v", opID, err)
	}

	if op.Status != models.OperationStatusPendingApproval {
		return nil, fmt.Errorf("operation %q is in status %q, not pending_approval", opID, op.Status)
	}

	ttl := s.cfg.Approval.TokenTTL.Duration
	if ttl == 0 {
		ttl = 1 * time.Hour
	}

	signingKey, err := signing.ResolveSigningKey(op.WorkingDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve signing key: %v", err)
	}

	token, err := audit.GenerateToken(op, approver, ttl, signingKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate approval token: %v", err)
	}
	token.PolicyBundleHash = s.policyEngine.BundleHash()

	op.ApprovalToken = token
	if err := op.TransitionTo(models.OperationStatusApproved); err != nil {
		return nil, fmt.Errorf("cannot approve: %v", err)
	}

	s.store.SaveOperation(op)
	s.store.SaveApproval(opID, token)

	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypeApprovalGranted,
			OperationID: op.ID,
			Approval:    &models.ApprovalInfo{TokenID: token.TokenID, Approver: approver},
		}
		s.logger.Log(entry)
	}

	return map[string]any{
		"approved":     true,
		"operation_id": opID,
		"token_id":     token.TokenID,
		"approver":     approver,
		"expires_at":   token.ExpiresAt.Format(time.RFC3339),
	}, nil
}

// resourceWeightsForTool returns the configured resource weights for the given tool.
func (s *Server) resourceWeightsForTool(name tool.ToolName) map[string]float64 {
	switch name {
	case tool.ToolKubectl:
		if w := s.cfg.Kubectl.ResourceWeights; len(w) > 0 {
			return w
		}
	case tool.ToolTerraform:
		if w := s.cfg.BlastRadius.ResourceWeights; len(w) > 0 {
			return w
		}
	}
	return make(map[string]float64)
}
