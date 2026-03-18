package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// --- Default config tests ---

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Version != "1" {
		t.Errorf("expected version '1', got %q", cfg.Version)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected host '127.0.0.1', got %q", cfg.Server.Host)
	}
	if cfg.Approval.TokenTTL.Duration != 1*time.Hour {
		t.Errorf("expected token_ttl 1h, got %v", cfg.Approval.TokenTTL.Duration)
	}
	if cfg.BlastRadius.AutoApproveBelow != 25 {
		t.Errorf("expected auto_approve_below 25, got %d", cfg.BlastRadius.AutoApproveBelow)
	}
	if cfg.BlastRadius.RequireReviewAbove != 50 {
		t.Errorf("expected require_review_above 50, got %d", cfg.BlastRadius.RequireReviewAbove)
	}
	if cfg.BlastRadius.BlockAbove != 100 {
		t.Errorf("expected block_above 100, got %d", cfg.BlastRadius.BlockAbove)
	}
	if !cfg.Terraform.Enabled {
		t.Error("expected terraform.enabled to be true")
	}
	if !cfg.Terraform.RequirePlanBeforeApply {
		t.Error("expected terraform.require_plan_before_apply to be true")
	}
	if cfg.Terraform.PlanOutputFormat != "json" {
		t.Errorf("expected plan_output_format 'json', got %q", cfg.Terraform.PlanOutputFormat)
	}
	if cfg.Audit.Format != "jsonl" {
		t.Errorf("expected audit format 'jsonl', got %q", cfg.Audit.Format)
	}
	if !cfg.Audit.HashChain {
		t.Error("expected audit.hash_chain to be true")
	}
	if cfg.Audit.MaxSizeMB != 50 {
		t.Errorf("expected audit.max_size_mb 50, got %d", cfg.Audit.MaxSizeMB)
	}
	if cfg.Agents.ClaudeCode.HookMode != "pre_and_post" {
		t.Errorf("expected hook_mode 'pre_and_post', got %q", cfg.Agents.ClaudeCode.HookMode)
	}
	if cfg.Agents.ClaudeCode.HookPort != 9091 {
		t.Errorf("expected hook_port 9091, got %d", cfg.Agents.ClaudeCode.HookPort)
	}
}

func TestDefaultConfigIsValid(t *testing.T) {
	cfg := DefaultConfig()
	if err := Validate(cfg); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
}

// --- Duration YAML parsing tests ---

func TestDurationUnmarshalYAML(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Duration
	}{
		{`"1h"`, 1 * time.Hour},
		{`"30m"`, 30 * time.Minute},
		{`"24h"`, 24 * time.Hour},
		{`"1h30m"`, 90 * time.Minute},
		{`"500ms"`, 500 * time.Millisecond},
	}

	for _, tt := range tests {
		var d Duration
		if err := yaml.Unmarshal([]byte(tt.input), &d); err != nil {
			t.Errorf("unmarshal %s: %v", tt.input, err)
			continue
		}
		if d.Duration != tt.expected {
			t.Errorf("unmarshal %s: got %v, want %v", tt.input, d.Duration, tt.expected)
		}
	}
}

func TestDurationUnmarshalYAMLInvalid(t *testing.T) {
	var d Duration
	err := yaml.Unmarshal([]byte(`"not_a_duration"`), &d)
	if err == nil {
		t.Error("expected error for invalid duration, got nil")
	}
}

func TestDurationMarshalYAML(t *testing.T) {
	d := Duration{Duration: 1 * time.Hour}
	data, err := yaml.Marshal(d)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(data) != "1h0m0s\n" {
		t.Errorf("expected '1h0m0s\\n', got %q", string(data))
	}
}

// --- YAML round-trip tests ---

func TestYAMLRoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BlastRadius.ResourceWeights = map[string]float64{
		"aws_iam_role": 10.0,
		"aws_s3_bucket": 5.0,
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var parsed Config
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if parsed.Server.Port != cfg.Server.Port {
		t.Errorf("port: got %d, want %d", parsed.Server.Port, cfg.Server.Port)
	}
	if parsed.Approval.TokenTTL.Duration != cfg.Approval.TokenTTL.Duration {
		t.Errorf("token_ttl: got %v, want %v", parsed.Approval.TokenTTL.Duration, cfg.Approval.TokenTTL.Duration)
	}
	if parsed.BlastRadius.ResourceWeights["aws_iam_role"] != 10.0 {
		t.Errorf("resource_weights[aws_iam_role]: got %v, want 10.0", parsed.BlastRadius.ResourceWeights["aws_iam_role"])
	}
}

// --- Load from file tests ---

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".palisade.yaml")

	content := `
version: "2"
server:
  port: 8080
  host: "0.0.0.0"
approval:
  token_ttl: "2h"
blast_radius:
  auto_approve_below: 10
  require_review_above: 40
  block_above: 80
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Overridden values
	if cfg.Version != "2" {
		t.Errorf("version: got %q, want '2'", cfg.Version)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("port: got %d, want 8080", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("host: got %q, want '0.0.0.0'", cfg.Server.Host)
	}
	if cfg.Approval.TokenTTL.Duration != 2*time.Hour {
		t.Errorf("token_ttl: got %v, want 2h", cfg.Approval.TokenTTL.Duration)
	}
	if cfg.BlastRadius.AutoApproveBelow != 10 {
		t.Errorf("auto_approve_below: got %d, want 10", cfg.BlastRadius.AutoApproveBelow)
	}

	// Defaults preserved for unspecified fields
	if !cfg.Terraform.Enabled {
		t.Error("expected terraform.enabled to remain true (default)")
	}
	if cfg.Audit.Format != "jsonl" {
		t.Errorf("expected audit.format to remain 'jsonl' (default), got %q", cfg.Audit.Format)
	}
}

func TestLoadFileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "bad.yaml")
	// Use a type mismatch: server.port as a nested map instead of int
	content := `
server:
  port:
    nested: "not_an_int"
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}

// --- Layer merge tests ---

func TestLayerMerge(t *testing.T) {
	dir := t.TempDir()

	// Simulate global config
	globalDir := filepath.Join(dir, ".palisade")
	if err := os.MkdirAll(globalDir, 0755); err != nil {
		t.Fatal(err)
	}
	globalCfg := `
server:
  port: 7070
  host: "192.168.1.1"
audit:
  format: "json"
`
	if err := os.WriteFile(filepath.Join(globalDir, "config.yaml"), []byte(globalCfg), 0644); err != nil {
		t.Fatal(err)
	}

	// Simulate project config that overrides port but not host
	projectDir := t.TempDir()
	projectCfg := `
server:
  port: 8888
`
	if err := os.WriteFile(filepath.Join(projectDir, ".palisade.yaml"), []byte(projectCfg), 0644); err != nil {
		t.Fatal(err)
	}

	// Manually test the merge logic
	cfg := DefaultConfig()

	// Apply global
	if err := mergeFromFile(cfg, filepath.Join(globalDir, "config.yaml")); err != nil {
		t.Fatalf("global merge: %v", err)
	}

	if cfg.Server.Port != 7070 {
		t.Errorf("after global merge, port: got %d, want 7070", cfg.Server.Port)
	}
	if cfg.Server.Host != "192.168.1.1" {
		t.Errorf("after global merge, host: got %q, want '192.168.1.1'", cfg.Server.Host)
	}
	if cfg.Audit.Format != "json" {
		t.Errorf("after global merge, audit.format: got %q, want 'json'", cfg.Audit.Format)
	}

	// Apply project (overrides port, inherits host from global)
	if err := mergeFromFile(cfg, filepath.Join(projectDir, ".palisade.yaml")); err != nil {
		t.Fatalf("project merge: %v", err)
	}

	if cfg.Server.Port != 8888 {
		t.Errorf("after project merge, port: got %d, want 8888", cfg.Server.Port)
	}
	// host should remain from global since project didn't specify it
	// Note: YAML unmarshal into existing struct preserves unset fields
	if cfg.Server.Host != "192.168.1.1" {
		t.Errorf("after project merge, host: got %q, want '192.168.1.1'", cfg.Server.Host)
	}
	// audit.format should remain from global
	if cfg.Audit.Format != "json" {
		t.Errorf("after project merge, audit.format: got %q, want 'json'", cfg.Audit.Format)
	}
	// defaults should still be preserved
	if !cfg.Terraform.Enabled {
		t.Error("expected terraform.enabled default preserved")
	}
}

func TestMergeFromFileMissing(t *testing.T) {
	cfg := DefaultConfig()
	err := mergeFromFile(cfg, "/nonexistent/config.yaml")
	if err != nil {
		t.Errorf("expected nil error for missing file, got: %v", err)
	}
	// Config should be unchanged
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port unchanged at 9090, got %d", cfg.Server.Port)
	}
}

// --- Validation tests ---

func TestValidateInvalidPort(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.Port = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for port 0")
	}

	cfg.Server.Port = 70000
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for port 70000")
	}
}

func TestValidateInvalidHost(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.Host = ""
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for empty host")
	}
}

func TestValidateInvalidPlanOutputFormat(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Terraform.PlanOutputFormat = "xml"
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for invalid plan_output_format")
	}
}

func TestValidateInvalidAuditFormat(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Audit.Format = "xml"
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for invalid audit format")
	}
}

func TestValidateInvalidAuditPath(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Audit.Path = ""
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for empty audit path")
	}
}

func TestValidateInvalidMaxSizeMB(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Audit.MaxSizeMB = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for max_size_mb 0")
	}
}

func TestValidateBlastRadiusOrdering(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BlastRadius.AutoApproveBelow = 60
	cfg.BlastRadius.RequireReviewAbove = 50
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for auto_approve_below > require_review_above")
	}

	cfg = DefaultConfig()
	cfg.BlastRadius.RequireReviewAbove = 120
	cfg.BlastRadius.BlockAbove = 100
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for require_review_above > block_above")
	}
}

func TestValidateInvalidTokenTTL(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Approval.TokenTTL.Duration = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for zero token_ttl")
	}

	cfg.Approval.TokenTTL.Duration = -1 * time.Hour
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for negative token_ttl")
	}
}

func TestValidateInvalidHookMode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Agents.ClaudeCode.HookMode = "invalid"
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for invalid hook_mode")
	}
}

func TestValidateInvalidHookPort(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Agents.ClaudeCode.HookPort = 0
	if err := Validate(cfg); err == nil {
		t.Error("expected validation error for hook_port 0")
	}
}

func TestValidateMultipleErrors(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.Port = 0
	cfg.Server.Host = ""
	cfg.Audit.Format = "invalid"

	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	errMsg := err.Error()
	// Should contain all three errors
	for _, expected := range []string{"server.port", "server.host", "audit.format"} {
		if !contains(errMsg, expected) {
			t.Errorf("expected error to mention %q, got: %s", expected, errMsg)
		}
	}
}

func TestValidateValidEnums(t *testing.T) {
	for _, format := range []string{"json", "text", "binary"} {
		cfg := DefaultConfig()
		cfg.Terraform.PlanOutputFormat = format
		if err := Validate(cfg); err != nil {
			t.Errorf("plan_output_format %q should be valid: %v", format, err)
		}
	}

	for _, format := range []string{"jsonl", "json", "csv"} {
		cfg := DefaultConfig()
		cfg.Audit.Format = format
		if err := Validate(cfg); err != nil {
			t.Errorf("audit format %q should be valid: %v", format, err)
		}
	}

	for _, mode := range []string{"pre_and_post", "pre_only", "post_only", "disabled"} {
		cfg := DefaultConfig()
		cfg.Agents.ClaudeCode.HookMode = mode
		if err := Validate(cfg); err != nil {
			t.Errorf("hook_mode %q should be valid: %v", mode, err)
		}
	}
}

// --- Load with validation failure ---

func TestLoadWithValidationFailure(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "bad.yaml")

	content := `
server:
  port: 99999
  host: ""
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Error("expected validation error from Load, got nil")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
