package config

import "time"

// DefaultConfig returns a Config populated with all spec-defined defaults.
func DefaultConfig() *Config {
	return &Config{
		Version: "1",
		Kubectl: KubectlConfig{
			Enabled:    false,
			BinaryPath: "kubectl",
			Namespace:  "default",
			DryRunMode: "server",
			ResourceWeights: map[string]float64{
				"Namespace":             8.0,
				"CustomResourceDefinition": 7.0,
				"StatefulSet":           5.0,
				"PersistentVolumeClaim": 5.0,
				"Deployment":            3.0,
				"Service":               3.0,
				"ConfigMap":             1.0,
				"Secret":                2.0,
				"Ingress":               2.0,
				"ServiceAccount":        2.0,
				"Role":                  2.0,
				"RoleBinding":           2.0,
				"ClusterRole":           4.0,
				"ClusterRoleBinding":    4.0,
			},
		},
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
