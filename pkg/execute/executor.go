package execute

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/safoinme/palisade/pkg/audit"
	"github.com/safoinme/palisade/pkg/models"
)

// Executor orchestrates Terraform plan/apply with saved-plan enforcement and state snapshots.
type Executor struct {
	terraformBin string
	store        *audit.Store
	logger       *audit.Logger
}

// NewExecutor creates an Executor with the given terraform binary path, audit store, and logger.
func NewExecutor(terraformBin string, store *audit.Store, logger *audit.Logger) *Executor {
	return &Executor{
		terraformBin: terraformBin,
		store:        store,
		logger:       logger,
	}
}

// Plan runs terraform plan, saves the plan file and JSON output, and returns the operation.
func (e *Executor) Plan(dir string, vars map[string]string, targets []string, varFiles []string) (*models.Operation, error) {
	op := models.NewOperation("terraform", dir, "default")

	if err := op.TransitionTo(models.OperationStatusPlanning); err != nil {
		return nil, fmt.Errorf("transition to planning: %w", err)
	}

	// Ensure the operation directory exists for the plan file.
	opDir := filepath.Join(dir, ".palisade", "operations", op.ID)
	if err := os.MkdirAll(opDir, 0755); err != nil {
		return nil, fmt.Errorf("create operation dir: %w", err)
	}

	planFile := filepath.Join(opDir, "plan.tfplan")

	// Build terraform plan args.
	args := []string{"plan", "-out=" + planFile, "-input=false"}
	for k, v := range vars {
		args = append(args, "-var", k+"="+v)
	}
	for _, t := range targets {
		args = append(args, "-target="+t)
	}
	for _, vf := range varFiles {
		args = append(args, "-var-file="+vf)
	}

	stdout, stderr, exitCode, err := RunTerraform(e.terraformBin, dir, args...)
	if err != nil {
		return nil, fmt.Errorf("run terraform plan: %w", err)
	}
	if exitCode != 0 {
		_ = op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("terraform plan failed (exit %d): %s", exitCode, stderr)
	}
	_ = stdout // plan stdout is informational

	// Convert plan to JSON.
	planJSON, stderrShow, exitCodeShow, err := RunTerraform(e.terraformBin, dir, "show", "-json", planFile)
	if err != nil {
		return nil, fmt.Errorf("run terraform show: %w", err)
	}
	if exitCodeShow != 0 {
		return nil, fmt.Errorf("terraform show failed (exit %d): %s", exitCodeShow, stderrShow)
	}

	// Compute plan hash.
	planHash, err := ComputeFileHash(planFile)
	if err != nil {
		return nil, fmt.Errorf("compute plan hash: %w", err)
	}

	op.PlanFile = planFile
	op.PlanHash = planHash
	op.PlanJSON = planJSON

	if err := op.TransitionTo(models.OperationStatusPendingAnalysis); err != nil {
		return nil, fmt.Errorf("transition to pending_analysis: %w", err)
	}

	if err := e.store.SaveOperation(op); err != nil {
		return nil, fmt.Errorf("save operation: %w", err)
	}

	// Log plan completed.
	entry := &models.AuditEntry{
		EventType:   models.EventTypePlanCompleted,
		OperationID: op.ID,
		Terraform: &models.TerraformInfo{
			Dir:       dir,
			Workspace: op.Workspace,
			PlanHash:  planHash,
		},
	}
	_ = e.logger.Log(entry)

	return op, nil
}

// Apply executes a saved terraform plan after verifying the approval token.
func (e *Executor) Apply(op *models.Operation, token *models.ApprovalToken, signingKey []byte, policyBundleHash string) (*models.ApplyOutcome, error) {
	// Verify approval token.
	if err := audit.VerifyToken(token, op, policyBundleHash, signingKey); err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	// Transition to applying.
	if err := op.TransitionTo(models.OperationStatusApplying); err != nil {
		return nil, fmt.Errorf("transition to applying: %w", err)
	}

	// Snapshot state before apply.
	_, snapshotErr := e.SnapshotState(op.TerraformDir, op.ID)
	if snapshotErr != nil {
		// State snapshot failure is not fatal — some backends may not support state pull.
		// Continue with apply.
	}

	// Run terraform apply with the saved plan.
	start := time.Now()
	stdout, stderr, exitCode, err := RunTerraform(e.terraformBin, op.TerraformDir, "apply", "-input=false", op.PlanFile)
	duration := time.Since(start)

	if err != nil {
		_ = op.TransitionTo(models.OperationStatusFailed)
		return nil, fmt.Errorf("run terraform apply: %w", err)
	}

	outcome := &models.ApplyOutcome{
		DurationMs: duration.Milliseconds(),
	}

	if exitCode != 0 {
		outcome.Status = models.ApplyStatusFailed
		outcome.Errors = []string{stderr}
		_ = op.TransitionTo(models.OperationStatusFailed)
	} else {
		outcome.Status = models.ApplyStatusSuccess
		outcome.Added, outcome.Changed, outcome.Destroyed = parseApplyOutput(stdout)
		_ = op.TransitionTo(models.OperationStatusCompleted)
	}

	op.Outcome = outcome
	_ = e.store.SaveOperation(op)
	_ = e.store.SaveOutcome(op.ID, outcome)

	// Log apply completed.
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
	_ = e.logger.Log(entry)

	return outcome, nil
}

// SnapshotState pulls the current terraform state and saves it as a snapshot.
func (e *Executor) SnapshotState(dir string, opID string) (string, error) {
	stdout, stderr, exitCode, err := RunTerraform(e.terraformBin, dir, "state", "pull")
	if err != nil {
		return "", fmt.Errorf("run terraform state pull: %w", err)
	}
	if exitCode != 0 {
		return "", fmt.Errorf("terraform state pull failed (exit %d): %s", exitCode, stderr)
	}

	if err := e.store.SaveStateSnapshot(opID, []byte(stdout)); err != nil {
		return "", fmt.Errorf("save state snapshot: %w", err)
	}

	snapshotPath := filepath.Join(dir, ".palisade", "snapshots", opID+".tfstate")
	return snapshotPath, nil
}

// Rollback restores state from a previously saved snapshot.
func (e *Executor) Rollback(opID string) error {
	op, err := e.store.LoadOperation(opID)
	if err != nil {
		return fmt.Errorf("load operation: %w", err)
	}

	snapshotPath := filepath.Join(op.TerraformDir, ".palisade", "snapshots", opID+".tfstate")
	data, err := os.ReadFile(snapshotPath)
	if err != nil {
		return fmt.Errorf("read snapshot: %w", err)
	}

	// Write state to a temp file for state push.
	tmpFile := filepath.Join(os.TempDir(), "palisade-rollback-"+opID+".tfstate")
	if err := os.WriteFile(tmpFile, data, 0600); err != nil {
		return fmt.Errorf("write temp state file: %w", err)
	}
	defer os.Remove(tmpFile)

	_, stderr, exitCode, err := RunTerraform(e.terraformBin, op.TerraformDir, "state", "push", tmpFile)
	if err != nil {
		return fmt.Errorf("run terraform state push: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("terraform state push failed (exit %d): %s", exitCode, stderr)
	}

	// Log rollback.
	entry := &models.AuditEntry{
		EventType:   "rollback_executed",
		OperationID: opID,
	}
	_ = e.logger.Log(entry)

	return nil
}

var applyOutputRe = regexp.MustCompile(`(\d+) added, (\d+) changed, (\d+) destroyed`)

// parseApplyOutput extracts add/change/destroy counts from terraform apply output.
func parseApplyOutput(output string) (added, changed, destroyed int) {
	matches := applyOutputRe.FindStringSubmatch(output)
	if len(matches) == 4 {
		added, _ = strconv.Atoi(matches[1])
		changed, _ = strconv.Atoi(matches[2])
		destroyed, _ = strconv.Atoi(matches[3])
	}
	return
}
