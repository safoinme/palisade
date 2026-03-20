package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/safoinme/palisade/pkg/analyze"
	"github.com/safoinme/palisade/pkg/models"
	"github.com/safoinme/palisade/pkg/tool"
)

func (s *Server) terraformBinary() string {
	if s.cfg.Terraform.BinaryPath != "" {
		return s.cfg.Terraform.BinaryPath
	}
	return "terraform"
}

func (s *Server) handleTerraformPlan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	workingDir, err := req.RequireString("working_dir")
	if err != nil {
		return toolError("missing required parameter: working_dir. Provide the path to your Terraform directory."), nil
	}

	if info, statErr := os.Stat(workingDir); statErr != nil || !info.IsDir() {
		return toolError(fmt.Sprintf("working_dir %q is not a valid directory. Check the path and try again.", workingDir)), nil
	}

	terraformTool, err := s.registry.Get(tool.ToolTerraform)
	if err != nil {
		return toolError("terraform tool not registered"), nil
	}

	result, err := s.planOrchestration(ctx, terraformTool, workingDir)
	if err != nil {
		return toolError(err.Error()), nil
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
	outcome.Added, outcome.Changed, outcome.Destroyed = tool.ParseTerraformApplyOutput(applyOut.String())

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

func (s *Server) handleKubectlPlan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	workingDir, err := req.RequireString("working_dir")
	if err != nil {
		return toolError("missing required parameter: working_dir. Provide the path to your Kubernetes manifests directory."), nil
	}

	if info, statErr := os.Stat(workingDir); statErr != nil || !info.IsDir() {
		return toolError(fmt.Sprintf("working_dir %q is not a valid directory.", workingDir)), nil
	}

	kubectlTool, err := s.registry.Get(tool.ToolKubectl)
	if err != nil {
		return toolError("kubectl tool not registered"), nil
	}

	result, err := s.planOrchestration(ctx, kubectlTool, workingDir)
	if err != nil {
		return toolError(err.Error()), nil
	}

	return toolJSON(result)
}

func (s *Server) handleKubectlApply(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	opID, err := req.RequireString("operation_id")
	if err != nil {
		return toolError("missing required parameter: operation_id."), nil
	}

	if s.store == nil {
		return toolError("audit store not configured."), nil
	}

	op, err := s.store.LoadOperation(opID)
	if err != nil {
		return toolError(fmt.Sprintf("operation %q not found: %v", opID, err)), nil
	}

	if op.Status != models.OperationStatusApproved {
		return toolError(fmt.Sprintf("operation %q is in status %q, not approved.", opID, op.Status)), nil
	}

	kubectlTool, regErr := s.registry.Get(tool.ToolKubectl)
	if regErr != nil {
		return toolError("kubectl tool not registered"), nil
	}

	if err := op.TransitionTo(models.OperationStatusApplying); err != nil {
		return toolError(fmt.Sprintf("cannot apply: %v", err)), nil
	}
	s.store.SaveOperation(op)

	start := time.Now()
	applyResult, err := kubectlTool.Apply(context.Background(), tool.ApplyOptions{Dir: op.WorkingDir})
	if err != nil {
		outcome := &models.ApplyOutcome{
			Status:     models.ApplyStatusFailed,
			Errors:     []string{err.Error()},
			DurationMs: time.Since(start).Milliseconds(),
		}
		op.Outcome = outcome
		op.TransitionTo(models.OperationStatusFailed)
		s.store.SaveOperation(op)
		return toolError(fmt.Sprintf("kubectl apply failed: %v", err)), nil
	}

	outcome := &models.ApplyOutcome{
		DurationMs: time.Since(start).Milliseconds(),
	}
	if applyResult.Success {
		outcome.Status = models.ApplyStatusSuccess
		outcome.Added = applyResult.Added
		outcome.Changed = applyResult.Changed
		op.TransitionTo(models.OperationStatusCompleted)
	} else {
		outcome.Status = models.ApplyStatusFailed
		outcome.Errors = applyResult.Errors
		op.TransitionTo(models.OperationStatusFailed)
	}

	op.Outcome = outcome
	s.store.SaveOperation(op)
	s.store.SaveOutcome(opID, outcome)

	return toolJSON(map[string]any{
		"operation_id": opID,
		"status":       outcome.Status,
		"added":        outcome.Added,
		"changed":      outcome.Changed,
		"duration_ms":  outcome.DurationMs,
	})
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

	approver := req.GetString("approver", "mcp-client")

	result, err := s.approveOrchestration(opID, approver)
	if err != nil {
		return toolError(err.Error()), nil
	}

	return toolJSON(result)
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

