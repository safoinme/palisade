package config

import (
	"fmt"
	"strings"
)

// Validate checks the config for invalid values.
func Validate(cfg *Config) error {
	var errs []string

	// Server port range
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		errs = append(errs, fmt.Sprintf("server.port must be between 1 and 65535, got %d", cfg.Server.Port))
	}

	// Server host must not be empty
	if cfg.Server.Host == "" {
		errs = append(errs, "server.host must not be empty")
	}

	// Terraform plan_output_format enum
	switch cfg.Terraform.PlanOutputFormat {
	case "json", "text", "binary":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("terraform.plan_output_format must be one of [json, text, binary], got %q", cfg.Terraform.PlanOutputFormat))
	}

	// Audit format enum
	switch cfg.Audit.Format {
	case "jsonl", "json", "csv":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("audit.format must be one of [jsonl, json, csv], got %q", cfg.Audit.Format))
	}

	// Audit path must not be empty
	if cfg.Audit.Path == "" {
		errs = append(errs, "audit.path must not be empty")
	}

	// Audit max_size_mb must be positive
	if cfg.Audit.MaxSizeMB < 1 {
		errs = append(errs, fmt.Sprintf("audit.max_size_mb must be positive, got %d", cfg.Audit.MaxSizeMB))
	}

	// BlastRadius thresholds must be ordered
	if cfg.BlastRadius.AutoApproveBelow > cfg.BlastRadius.RequireReviewAbove {
		errs = append(errs, "blast_radius.auto_approve_below must be <= require_review_above")
	}
	if cfg.BlastRadius.RequireReviewAbove > cfg.BlastRadius.BlockAbove {
		errs = append(errs, "blast_radius.require_review_above must be <= block_above")
	}

	// Token TTL must be positive
	if cfg.Approval.TokenTTL.Duration <= 0 {
		errs = append(errs, "approval.token_ttl must be a positive duration")
	}

	// Agent hook_mode enum
	switch cfg.Agents.ClaudeCode.HookMode {
	case "pre_and_post", "pre_only", "post_only", "disabled":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("agents.claude_code.hook_mode must be one of [pre_and_post, pre_only, post_only, disabled], got %q", cfg.Agents.ClaudeCode.HookMode))
	}

	// Agent hook_port range
	if cfg.Agents.ClaudeCode.HookPort < 1 || cfg.Agents.ClaudeCode.HookPort > 65535 {
		errs = append(errs, fmt.Sprintf("agents.claude_code.hook_port must be between 1 and 65535, got %d", cfg.Agents.ClaudeCode.HookPort))
	}

	if len(errs) > 0 {
		return fmt.Errorf("config validation failed:\n  - %s", strings.Join(errs, "\n  - "))
	}

	return nil
}
