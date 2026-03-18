package mcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/palisade-dev/palisade/pkg/analyze"
	"github.com/palisade-dev/palisade/pkg/audit"
	"github.com/palisade-dev/palisade/pkg/decide"
	"github.com/palisade-dev/palisade/pkg/models"
)

func (s *Server) terraformBinary() string {
	if s.cfg.Terraform.BinaryPath != "" {
		return s.cfg.Terraform.BinaryPath
	}
	return "terraform"
}

func (s *Server) handleTerraformPlan(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	workingDir, err := req.RequireString("working_dir")
	if err != nil {
		return toolError("missing required parameter: working_dir. Provide the path to your Terraform directory."), nil
	}

	if info, statErr := os.Stat(workingDir); statErr != nil || !info.IsDir() {
		return toolError(fmt.Sprintf("working_dir %q is not a valid directory. Check the path and try again.", workingDir)), nil
	}

	// Build terraform plan command
	args := []string{"plan", "-out=tfplan", "-input=false"}

	if vars := req.GetArguments()["vars"]; vars != nil {
		if varMap, ok := vars.(map[string]any); ok {
			for k, v := range varMap {
				args = append(args, fmt.Sprintf("-var=%s=%v", k, v))
			}
		}
	}

	for _, t := range req.GetStringSlice("targets", nil) {
		args = append(args, fmt.Sprintf("-target=%s", t))
	}
	for _, vf := range req.GetStringSlice("var_files", nil) {
		args = append(args, fmt.Sprintf("-var-file=%s", vf))
	}

	// Create operation
	op := models.NewOperation(workingDir, "default")

	// Run terraform plan
	if err := op.TransitionTo(models.OperationStatusPlanning); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}

	cmd := exec.Command(s.terraformBinary(), args...)
	cmd.Dir = workingDir
	var planStderr bytes.Buffer
	cmd.Stderr = &planStderr

	if err := cmd.Run(); err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("terraform plan failed: %v\n%s\nEnsure Terraform is initialized in %s.", err, planStderr.String(), workingDir)), nil
	}

	// Convert plan to JSON
	showCmd := exec.Command(s.terraformBinary(), "show", "-json", "tfplan")
	showCmd.Dir = workingDir
	planJSON, err := showCmd.Output()
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("terraform show failed: %v. The plan file may be corrupted.", err)), nil
	}

	// Compute plan hash
	hash := sha256.Sum256(planJSON)
	op.PlanHash = fmt.Sprintf("%x", hash[:])

	if err := op.TransitionTo(models.OperationStatusPendingAnalysis); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}
	if err := op.TransitionTo(models.OperationStatusAnalyzing); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}

	// Analyze blast radius
	plan, err := analyze.ParsePlanJSONBytes(planJSON)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("failed to parse plan: %v", err)), nil
	}

	weights := s.cfg.BlastRadius.ResourceWeights
	if weights == nil {
		weights = make(map[string]float64)
	}
	blastReport := analyze.ComputeBlastRadius(plan, weights)
	op.BlastRadius = blastReport

	// Evaluate policies
	policyResults, err := s.policyEngine.Evaluate(planJSON, nil)
	if err != nil {
		op.TransitionTo(models.OperationStatusFailed)
		return toolError(fmt.Sprintf("policy evaluation failed: %v", err)), nil
	}
	op.PolicyResults = policyResults

	if err := op.TransitionTo(models.OperationStatusPendingDecision); err != nil {
		return toolError(fmt.Sprintf("internal error: %v", err)), nil
	}

	// Make decision
	decision := decide.Evaluate(blastReport, policyResults, &s.cfg.BlastRadius, op.Workspace, &s.cfg.Approval)
	op.Decision = string(decision.Decision)

	// Transition based on decision
	switch decision.Decision {
	case decide.Allow:
		op.TransitionTo(models.OperationStatusApproved)
	case decide.Block:
		op.TransitionTo(models.OperationStatusDenied)
	case decide.Review:
		op.TransitionTo(models.OperationStatusPendingApproval)
	}

	// Persist operation and plan
	if s.store != nil {
		s.store.SaveOperation(op)
		s.store.SavePlanJSON(op.ID, planJSON)
	}

	// Log audit entry
	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanCompleted,
			OperationID: op.ID,
			Terraform:   &models.TerraformInfo{Dir: workingDir, Workspace: op.Workspace, PlanHash: op.PlanHash},
			Analysis:    &models.AnalysisInfo{BlastRadius: blastReport},
			Policy:      &models.PolicyInfo{Results: policyResults},
			Decision:    &models.DecisionInfo{Decision: op.Decision, Reason: strings.Join(decision.Reasons, "; ")},
		}
		s.logger.Log(entry)
	}

	expiresAt := ""
	if decision.ApprovalRequired {
		expiresAt = time.Now().Add(s.cfg.Approval.TokenTTL.Duration).Format(time.RFC3339)
	}

	result := map[string]any{
		"operation_id":      op.ID,
		"plan_hash":         op.PlanHash,
		"blast_radius":      blastReport,
		"policy_results":    policyResults,
		"decision":          op.Decision,
		"approval_required": decision.ApprovalRequired,
		"expires_at":        expiresAt,
	}

	return toolJSON(result)
}

func (s *Server) handleTerraformApply(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	opID, err := req.RequireString("operation_id")
	if err != nil {
		return toolError("missing required parameter: operation_id. Provide the operation ID from a previous terraform_plan call."), nil
	}

	if s.store == nil {
		return toolError("audit store not configured. Cannot load operations."), nil
	}

	// Load operation
	op, err := s.store.LoadOperation(opID)
	if err != nil {
		return toolError(fmt.Sprintf("operation %q not found: %v. Run terraform_plan first.", opID, err)), nil
	}

	// Check operation is approved
	if op.Status != models.OperationStatusApproved {
		return toolError(fmt.Sprintf("operation %q is in status %q, not approved. Use approve_operation first if approval is pending.", opID, op.Status)), nil
	}

	// Snapshot state before apply if configured
	if s.cfg.Terraform.StateSnapshot {
		stateCmd := exec.Command(s.terraformBinary(), "state", "pull")
		stateCmd.Dir = op.TerraformDir
		stateData, err := stateCmd.Output()
		if err == nil && len(stateData) > 0 {
			s.store.SaveStateSnapshot(opID, stateData)
			op.StateSnapshot = opID + ".tfstate"
		}
	}

	// Transition to applying
	if err := op.TransitionTo(models.OperationStatusApplying); err != nil {
		return toolError(fmt.Sprintf("cannot apply: %v", err)), nil
	}
	s.store.SaveOperation(op)

	// Run terraform apply
	start := time.Now()
	applyCmd := exec.Command(s.terraformBinary(), "apply", "-input=false", "-auto-approve", "tfplan")
	applyCmd.Dir = op.TerraformDir
	var applyOut, applyErr bytes.Buffer
	applyCmd.Stdout = &applyOut
	applyCmd.Stderr = &applyErr

	outcome := &models.ApplyOutcome{}
	if err := applyCmd.Run(); err != nil {
		outcome.Status = models.ApplyStatusFailed
		outcome.Errors = []string{err.Error(), applyErr.String()}
		outcome.DurationMs = time.Since(start).Milliseconds()
		op.Outcome = outcome
		op.TransitionTo(models.OperationStatusFailed)
		s.store.SaveOperation(op)
		s.store.SaveOutcome(opID, outcome)

		if s.logger != nil {
			entry := &models.AuditEntry{
				EventType:   models.EventTypeApplyCompleted,
				OperationID: op.ID,
				Outcome:     &models.OutcomeInfo{Status: string(outcome.Status)},
			}
			s.logger.Log(entry)
		}

		return toolError(fmt.Sprintf("terraform apply failed: %v\n%s", err, applyErr.String())), nil
	}

	outcome.Status = models.ApplyStatusSuccess
	outcome.DurationMs = time.Since(start).Milliseconds()
	parseApplyOutput(applyOut.String(), outcome)

	op.Outcome = outcome
	op.TransitionTo(models.OperationStatusCompleted)
	s.store.SaveOperation(op)
	s.store.SaveOutcome(opID, outcome)

	if s.logger != nil {
		entry := &models.AuditEntry{
			EventType:   models.EventTypeApplyCompleted,
			OperationID: op.ID,
			Outcome: &models.OutcomeInfo{
				Status:    string(outcome.Status),
				Added:     outcome.Added,
				Changed:   outcome.Changed,
				Destroyed: outcome.Destroyed,
			},
		}
		s.logger.Log(entry)
	}

	result := map[string]any{
		"operation_id":   opID,
		"status":         outcome.Status,
		"added":          outcome.Added,
		"changed":        outcome.Changed,
		"destroyed":      outcome.Destroyed,
		"duration_ms":    outcome.DurationMs,
		"state_snapshot": op.StateSnapshot,
	}

	return toolJSON(result)
}

func (s *Server) handleBlastRadius(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := req.RequireString("plan_json_path")
	if err != nil {
		return toolError("missing required parameter: plan_json_path. Provide the path to a Terraform plan JSON file."), nil
	}

	plan, err := analyze.ParsePlanJSON(path)
	if err != nil {
		return toolError(fmt.Sprintf("failed to parse plan at %q: %v. Ensure the file is a valid terraform show -json output.", path, err)), nil
	}

	weights := s.cfg.BlastRadius.ResourceWeights
	if weights == nil {
		weights = make(map[string]float64)
	}
	report := analyze.ComputeBlastRadius(plan, weights)

	return toolJSON(report)
}

func (s *Server) handleCheckPolicy(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := req.RequireString("plan_json_path")
	if err != nil {
		return toolError("missing required parameter: plan_json_path. Provide the path to a Terraform plan JSON file."), nil
	}

	planJSON, err := os.ReadFile(path)
	if err != nil {
		return toolError(fmt.Sprintf("failed to read plan at %q: %v. Check that the file exists.", path, err)), nil
	}

	results, err := s.policyEngine.Evaluate(planJSON, nil)
	if err != nil {
		return toolError(fmt.Sprintf("policy evaluation failed: %v", err)), nil
	}

	// Apply filter if specified
	filter := req.GetStringSlice("policy_filter", nil)
	if len(filter) > 0 {
		filterSet := make(map[string]bool, len(filter))
		for _, f := range filter {
			filterSet[f] = true
		}
		var filtered []models.PolicyReport
		for _, r := range results {
			if filterSet[r.Name] {
				filtered = append(filtered, r)
			}
		}
		results = filtered
	}

	return toolJSON(map[string]any{
		"policy_results": results,
		"bundle_hash":    s.policyEngine.BundleHash(),
	})
}

func (s *Server) handleStateList(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	workingDir, err := req.RequireString("working_dir")
	if err != nil {
		return toolError("missing required parameter: working_dir. Provide the path to your Terraform directory."), nil
	}

	if info, statErr := os.Stat(workingDir); statErr != nil || !info.IsDir() {
		return toolError(fmt.Sprintf("working_dir %q is not a valid directory. Check the path and try again.", workingDir)), nil
	}

	cmd := exec.Command(s.terraformBinary(), "state", "list")
	cmd.Dir = workingDir
	out, err := cmd.Output()
	if err != nil {
		return toolError(fmt.Sprintf("terraform state list failed: %v. Ensure Terraform is initialized in %s.", err, workingDir)), nil
	}

	var resources []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			resources = append(resources, line)
		}
	}

	return toolJSON(map[string]any{
		"resources": resources,
	})
}

func (s *Server) handleApproveOperation(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	opID, err := req.RequireString("operation_id")
	if err != nil {
		return toolError("missing required parameter: operation_id. Provide the operation ID to approve."), nil
	}

	if s.store == nil {
		return toolError("audit store not configured. Cannot load operations."), nil
	}

	op, err := s.store.LoadOperation(opID)
	if err != nil {
		return toolError(fmt.Sprintf("operation %q not found: %v. Run terraform_plan first.", opID, err)), nil
	}

	if op.Status != models.OperationStatusPendingApproval {
		return toolError(fmt.Sprintf("operation %q is in status %q, not pending_approval. Only pending_approval operations can be approved.", opID, op.Status)), nil
	}

	approver := req.GetString("approver", "mcp-client")
	ttl := s.cfg.Approval.TokenTTL.Duration
	if ttl == 0 {
		ttl = 1 * time.Hour
	}

	signingKey := []byte("palisade-signing-key")
	token, err := audit.GenerateToken(op, approver, ttl, signingKey)
	if err != nil {
		return toolError(fmt.Sprintf("failed to generate approval token: %v", err)), nil
	}
	token.PolicyBundleHash = s.policyEngine.BundleHash()

	op.ApprovalToken = token
	if err := op.TransitionTo(models.OperationStatusApproved); err != nil {
		return toolError(fmt.Sprintf("cannot approve: %v", err)), nil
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

	return toolJSON(map[string]any{
		"approved":     true,
		"operation_id": opID,
		"token_id":     token.TokenID,
		"approver":     approver,
		"expires_at":   token.ExpiresAt.Format(time.RFC3339),
	})
}

// toolError returns an MCP error result with actionable message.
func toolError(msg string) *mcp.CallToolResult {
	return mcp.NewToolResultError(msg)
}

// toolJSON marshals data into a JSON text result.
func toolJSON(data any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return toolError(fmt.Sprintf("failed to marshal response: %v", err)), nil
	}
	return mcp.NewToolResultText(string(b)), nil
}

// parseApplyOutput extracts resource counts from terraform apply output.
func parseApplyOutput(output string, outcome *models.ApplyOutcome) {
	// Terraform outputs a line like: "Apply complete! Resources: 1 added, 2 changed, 3 destroyed."
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "Apply complete!") {
			fmt.Sscanf(line, "Apply complete! Resources: %d added, %d changed, %d destroyed.",
				&outcome.Added, &outcome.Changed, &outcome.Destroyed)
			return
		}
	}
}
