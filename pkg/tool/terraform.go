package tool

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// TerraformTool implements the Tool interface for Terraform and OpenTofu.
type TerraformTool struct {
	binaryPath string
}

// NewTerraformTool creates a TerraformTool with the given binary path.
// Pass "terraform" or "tofu" for OpenTofu compatibility.
func NewTerraformTool(binaryPath string) *TerraformTool {
	if binaryPath == "" {
		binaryPath = "terraform"
	}
	return &TerraformTool{binaryPath: binaryPath}
}

func (t *TerraformTool) Name() ToolName { return ToolTerraform }

func (t *TerraformTool) Plan(ctx context.Context, opts PlanOptions) ([]byte, string, error) {
	planFile := filepath.Join(opts.Dir, "tfplan")

	args := []string{"plan", "-out=" + planFile, "-input=false"}
	for k, v := range opts.Vars {
		args = append(args, "-var", k+"="+v)
	}
	for _, vf := range opts.VarFiles {
		args = append(args, "-var-file="+vf)
	}
	for _, target := range opts.Targets {
		args = append(args, "-target="+target)
	}

	_, stderr, exitCode, err := runCommand(ctx, t.binaryPath, opts.Dir, args...)
	if err != nil {
		return nil, "", fmt.Errorf("running terraform plan: %w", err)
	}
	if exitCode != 0 {
		return nil, "", fmt.Errorf("terraform plan failed (exit %d): %s", exitCode, stderr)
	}

	// Convert to JSON
	planJSON, stderrShow, exitCodeShow, err := runCommand(ctx, t.binaryPath, opts.Dir, "show", "-json", planFile)
	if err != nil {
		return nil, "", fmt.Errorf("running terraform show: %w", err)
	}
	if exitCodeShow != 0 {
		return nil, "", fmt.Errorf("terraform show failed (exit %d): %s", exitCodeShow, stderrShow)
	}

	return []byte(planJSON), planFile, nil
}

func (t *TerraformTool) Apply(ctx context.Context, opts ApplyOptions) (*ApplyResult, error) {
	args := []string{"apply", "-input=false"}
	if opts.PlanFile != "" {
		args = append(args, opts.PlanFile)
	}

	stdout, stderr, exitCode, err := runCommand(ctx, t.binaryPath, opts.Dir, args...)
	if err != nil {
		return nil, fmt.Errorf("running terraform apply: %w", err)
	}

	result := &ApplyResult{}
	if exitCode != 0 {
		result.Success = false
		result.Errors = []string{stderr}
		result.Output = stdout
		return result, nil
	}

	result.Success = true
	result.Output = stdout
	result.Added, result.Changed, result.Destroyed = ParseTerraformApplyOutput(stdout)
	return result, nil
}

// terraformPlan represents the JSON structure of a terraform plan.
type terraformPlan struct {
	FormatVersion    string                   `json:"format_version"`
	TerraformVersion string                   `json:"terraform_version"`
	ResourceChanges  []terraformResourceChange `json:"resource_changes"`
}

type terraformResourceChange struct {
	Address      string          `json:"address"`
	Type         string          `json:"type"`
	Name         string          `json:"name"`
	ProviderName string          `json:"provider_name"`
	Change       terraformChange `json:"change"`
}

type terraformChange struct {
	Actions []string        `json:"actions"`
	Before  json.RawMessage `json:"before"`
	After   json.RawMessage `json:"after"`
}

func (t *TerraformTool) ParsePlan(data []byte) (*NormalizedPlan, error) {
	var tfPlan terraformPlan
	if err := json.Unmarshal(data, &tfPlan); err != nil {
		return nil, fmt.Errorf("parsing terraform plan JSON: %w", err)
	}

	changes := make([]NormalizedChange, 0, len(tfPlan.ResourceChanges))
	for _, rc := range tfPlan.ResourceChanges {
		action := TerraformPrimaryAction(rc.Change.Actions)
		changes = append(changes, NormalizedChange{
			Address:      rc.Address,
			ResourceType: rc.Type,
			Action:       action,
			Provider:     rc.ProviderName,
			Before:       rc.Change.Before,
			After:        rc.Change.After,
		})
	}

	return &NormalizedPlan{
		Tool:            ToolTerraform,
		ResourceChanges: changes,
		RawJSON:         data,
	}, nil
}

func (t *TerraformTool) StatePull(ctx context.Context, dir string) ([]byte, error) {
	stdout, stderr, exitCode, err := runCommand(ctx, t.binaryPath, dir, "state", "pull")
	if err != nil {
		return nil, fmt.Errorf("running terraform state pull: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("terraform state pull failed (exit %d): %s", exitCode, stderr)
	}
	return []byte(stdout), nil
}

func (t *TerraformTool) IsDangerous(subcommand string) bool {
	switch subcommand {
	case "apply", "destroy", "import":
		return true
	default:
		return false
	}
}

func (t *TerraformTool) DetectProject(dir string) bool {
	// Check for .tf files
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tf") {
			return true
		}
	}

	// Check for .terraform directory
	info, err := os.Stat(filepath.Join(dir, ".terraform"))
	return err == nil && info.IsDir()
}

// TerraformPrimaryAction determines the primary action from terraform's action list.
func TerraformPrimaryAction(actions []string) Action {
	if len(actions) == 0 {
		return ActionNoOp
	}
	if len(actions) == 2 {
		hasDelete := false
		hasCreate := false
		for _, a := range actions {
			if a == "delete" {
				hasDelete = true
			}
			if a == "create" {
				hasCreate = true
			}
		}
		if hasDelete && hasCreate {
			return ActionReplace
		}
	}
	switch actions[0] {
	case "create":
		return ActionCreate
	case "update":
		return ActionUpdate
	case "delete":
		return ActionDelete
	case "read":
		return ActionRead
	default:
		return ActionNoOp
	}
}

// ParseTerraformApplyOutput extracts resource counts from terraform apply output.
func ParseTerraformApplyOutput(output string) (added, changed, destroyed int) {
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "Apply complete!") {
			fmt.Sscanf(line, "Apply complete! Resources: %d added, %d changed, %d destroyed.",
				&added, &changed, &destroyed)
			return
		}
	}
	return
}

// runCommand executes a command and returns stdout, stderr, exit code.
// It strips dangerous flags like --auto-approve and --force.
func runCommand(ctx context.Context, bin, dir string, args ...string) (stdout, stderr string, exitCode int, err error) {
	args = stripDangerousArgs(args)

	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err = cmd.Run()
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			} else {
				exitCode = 1
			}
			err = nil
		}
		return
	}

	return
}

var dangerousArgSet = map[string]bool{
	"--auto-approve": true,
	"-auto-approve":  true,
	"--force":        true,
}

func stripDangerousArgs(args []string) []string {
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if !dangerousArgSet[arg] {
			filtered = append(filtered, arg)
		}
	}
	return filtered
}
