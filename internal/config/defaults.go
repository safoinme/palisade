package config

import "time"

// DefaultConfig returns a Config populated with all spec-defined defaults.
func DefaultConfig() *Config {
	return &Config{
		Version: "1",
		Terraform: TerraformConfig{
			Enabled:                true,
			RequirePlanBeforeApply: true,
			StateSnapshot:          true,
			PlanOutputFormat:       "json",
			BinaryPath:             "terraform",
			WorkingDirs:            []string{"."},
		},
		BlastRadius: BlastRadiusConfig{
			AutoApproveBelow:   25,
			RequireReviewAbove: 50,
			BlockAbove:         100,
			ResourceWeights:    map[string]float64{},
		},
		Policies: PoliciesConfig{
			Builtin:              []string{"no_wildcard_iam", "require_tags"},
			CustomRegoDir:        "",
			ChangeCountThreshold: 10,
			RequiredTags:         []string{},
		},
		Approval: ApprovalConfig{
			TokenTTL:              Duration{Duration: 1 * time.Hour},
			RequireForWorkspaces:  []string{"production"},
			AutoApproveWorkspaces: []string{"dev"},
		},
		Agents: AgentsConfig{
			ClaudeCode: ClaudeCodeConfig{
				HookMode: "pre_and_post",
				HookPort: 9091,
			},
			Codex: CodexConfig{
				GenerateExecPolicy: true,
			},
			Universal: UniversalConfig{
				PathShim: true,
			},
		},
		Audit: AuditConfig{
			Format:    "jsonl",
			Path:      ".palisade/audit.jsonl",
			HashChain: true,
			MaxSizeMB: 50,
		},
		Server: ServerConfig{
			Port: 9090,
			Host: "127.0.0.1",
		},
	}
}
