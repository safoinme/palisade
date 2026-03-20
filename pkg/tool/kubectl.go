package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// KubectlTool implements the Tool interface for kubectl.
type KubectlTool struct {
	binaryPath string
	context    string
	namespace  string
	dryRunMode string
}

// KubectlOpts configures a KubectlTool.
type KubectlOpts struct {
	BinaryPath string
	Context    string
	Namespace  string
	DryRunMode string
}

// NewKubectlTool creates a KubectlTool with the given options.
func NewKubectlTool(opts KubectlOpts) *KubectlTool {
	if opts.BinaryPath == "" {
		opts.BinaryPath = "kubectl"
	}
	if opts.DryRunMode == "" {
		opts.DryRunMode = "server"
	}
	return &KubectlTool{
		binaryPath: opts.BinaryPath,
		context:    opts.Context,
		namespace:  opts.Namespace,
		dryRunMode: opts.DryRunMode,
	}
}

func (k *KubectlTool) Name() ToolName { return ToolKubectl }

func (k *KubectlTool) Plan(ctx context.Context, opts PlanOptions) ([]byte, string, error) {
	manifests, err := FindManifests(opts.Dir)
	if err != nil {
		return nil, "", fmt.Errorf("finding manifests: %w", err)
	}
	if len(manifests) == 0 {
		return nil, "", fmt.Errorf("no Kubernetes manifests found in %q", opts.Dir)
	}

	args := []string{"apply", "--dry-run=" + k.dryRunMode, "-o", "json"}
	args = append(args, k.contextArgs()...)
	for _, m := range manifests {
		args = append(args, "-f", m)
	}

	stdout, stderr, exitCode, err := runCommand(ctx, k.binaryPath, opts.Dir, args...)
	if err != nil {
		return nil, "", fmt.Errorf("running kubectl dry-run: %w", err)
	}
	if exitCode != 0 {
		return nil, "", fmt.Errorf("kubectl dry-run failed (exit %d): %s", exitCode, stderr)
	}

	return []byte(stdout), "", nil
}

func (k *KubectlTool) Apply(ctx context.Context, opts ApplyOptions) (*ApplyResult, error) {
	dir := opts.Dir

	manifests, err := FindManifests(dir)
	if err != nil {
		return nil, fmt.Errorf("finding manifests: %w", err)
	}

	args := []string{"apply"}
	args = append(args, k.contextArgs()...)
	for _, m := range manifests {
		args = append(args, "-f", m)
	}

	stdout, stderr, exitCode, err := runCommand(ctx, k.binaryPath, dir, args...)
	if err != nil {
		return nil, fmt.Errorf("running kubectl apply: %w", err)
	}

	result := &ApplyResult{Output: stdout}
	if exitCode != 0 {
		result.Errors = []string{stderr}
		return result, nil
	}

	result.Success = true
	result.Added, result.Changed = parseKubectlApplyOutput(stdout)
	return result, nil
}

func (k *KubectlTool) ParsePlan(data []byte) (*NormalizedPlan, error) {
	changes, err := ParseDryRunOutput(data, ActionUpdate)
	if err != nil {
		return nil, fmt.Errorf("parsing kubectl plan: %w", err)
	}

	return &NormalizedPlan{
		Tool:            ToolKubectl,
		ResourceChanges: changes,
		RawJSON:         data,
	}, nil
}

func (k *KubectlTool) StatePull(ctx context.Context, dir string) ([]byte, error) {
	args := []string{"get", "all", "-o", "json"}
	args = append(args, k.contextArgs()...)

	stdout, stderr, exitCode, err := runCommand(ctx, k.binaryPath, dir, args...)
	if err != nil {
		return nil, fmt.Errorf("running kubectl get: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("kubectl get failed (exit %d): %s", exitCode, stderr)
	}
	return []byte(stdout), nil
}

func (k *KubectlTool) IsDangerous(subcommand string) bool {
	switch subcommand {
	case "apply", "delete", "replace", "patch", "scale", "drain", "cordon", "taint":
		return true
	default:
		return false
	}
}

func (k *KubectlTool) DetectProject(dir string) bool {
	// Check for kustomization.yaml
	for _, name := range []string{"kustomization.yaml", "kustomization.yml", "Kustomization"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}

	// Check for YAML files with apiVersion
	manifests, err := FindManifests(dir)
	return err == nil && len(manifests) > 0
}

func (k *KubectlTool) contextArgs() []string {
	var args []string
	if k.context != "" {
		args = append(args, "--context="+k.context)
	}
	if k.namespace != "" {
		args = append(args, "--namespace="+k.namespace)
	}
	return args
}

// parseKubectlApplyOutput extracts created/configured counts from kubectl apply output.
func parseKubectlApplyOutput(output string) (created, configured int) {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, "created") {
			created++
		} else if strings.HasSuffix(line, "configured") {
			configured++
		}
	}
	return
}

// BuildDeletePlan builds a NormalizedPlan for kubectl delete operations
// by fetching current state of the resources to be deleted.
func (k *KubectlTool) BuildDeletePlan(ctx context.Context, resourceType, name, namespace string) (*NormalizedPlan, error) {
	if namespace == "" {
		namespace = "default"
	}

	args := []string{"get", resourceType, name, "-n", namespace, "-o", "json"}
	args = append(args, k.contextArgs()...)

	stdout, stderr, exitCode, err := runCommand(ctx, k.binaryPath, ".", args...)
	if err != nil {
		return nil, fmt.Errorf("running kubectl get: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("kubectl get failed (exit %d): %s", exitCode, stderr)
	}

	changes, err := ParseDryRunOutput([]byte(stdout), ActionDelete)
	if err != nil {
		return nil, fmt.Errorf("parsing delete plan: %w", err)
	}

	return &NormalizedPlan{
		Tool:            ToolKubectl,
		ResourceChanges: changes,
		RawJSON:         json.RawMessage(stdout),
	}, nil
}
