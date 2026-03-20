package config

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration wraps time.Duration with custom YAML unmarshaling
// to support human-readable strings like "1h", "30m", "24h".
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", s, err)
	}
	d.Duration = parsed
	return nil
}

func (d Duration) MarshalYAML() (interface{}, error) {
	return d.Duration.String(), nil
}

// Config is the top-level Palisade configuration matching .palisade.yaml schema.
type Config struct {
	Version     string           `yaml:"version"`
	Terraform   TerraformConfig  `yaml:"terraform"`
	Kubectl     KubectlConfig    `yaml:"kubectl"`
	BlastRadius BlastRadiusConfig `yaml:"blast_radius"`
	Policies    PoliciesConfig   `yaml:"policies"`
	Approval    ApprovalConfig   `yaml:"approval"`
	Agents      AgentsConfig     `yaml:"agents"`
	Audit       AuditConfig      `yaml:"audit"`
	Server      ServerConfig     `yaml:"server"`
}

// KubectlConfig holds configuration for kubectl integration.
type KubectlConfig struct {
	Enabled         bool               `yaml:"enabled"`
	BinaryPath      string             `yaml:"binary_path"`
	Context         string             `yaml:"context"`
	Namespace       string             `yaml:"namespace"`
	DryRunMode      string             `yaml:"dry_run_mode"`
	ResourceWeights map[string]float64 `yaml:"resource_weights"`
}

type TerraformConfig struct {
	Enabled                bool     `yaml:"enabled"`
	RequirePlanBeforeApply bool     `yaml:"require_plan_before_apply"`
	StateSnapshot          bool     `yaml:"state_snapshot"`
	PlanOutputFormat       string   `yaml:"plan_output_format"`
	BinaryPath             string   `yaml:"binary_path"`
	WorkingDirs            []string `yaml:"working_dirs"`
}

type BlastRadiusConfig struct {
	AutoApproveBelow   int                `yaml:"auto_approve_below"`
	RequireReviewAbove int                `yaml:"require_review_above"`
	BlockAbove         int                `yaml:"block_above"`
	ResourceWeights    map[string]float64 `yaml:"resource_weights"`
}

type PoliciesConfig struct {
	Builtin              []string `yaml:"builtin"`
	CustomRegoDir        string   `yaml:"custom_rego_dir"`
	ChangeCountThreshold int      `yaml:"change_count_threshold"`
	RequiredTags         []string `yaml:"required_tags"`
}

type ApprovalConfig struct {
	TokenTTL              Duration `yaml:"token_ttl"`
	RequireForWorkspaces  []string `yaml:"require_for_workspaces"`
	AutoApproveWorkspaces []string `yaml:"auto_approve_workspaces"`
}

type ClaudeCodeConfig struct {
	HookMode string `yaml:"hook_mode"`
	HookPort int    `yaml:"hook_port"`
}

type CodexConfig struct {
	GenerateExecPolicy bool `yaml:"generate_exec_policy"`
}

type UniversalConfig struct {
	PathShim bool `yaml:"path_shim"`
}

type AgentsConfig struct {
	ClaudeCode ClaudeCodeConfig `yaml:"claude_code"`
	Codex      CodexConfig      `yaml:"codex"`
	Universal  UniversalConfig  `yaml:"universal"`
}

type AuditConfig struct {
	Format    string `yaml:"format"`
	Path      string `yaml:"path"`
	HashChain bool   `yaml:"hash_chain"`
	MaxSizeMB int    `yaml:"max_size_mb"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}
