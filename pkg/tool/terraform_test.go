package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTerraformToolName(t *testing.T) {
	tt := NewTerraformTool("")
	if tt.Name() != ToolTerraform {
		t.Errorf("expected %q, got %q", ToolTerraform, tt.Name())
	}
}

func TestTerraformToolDefaultBinary(t *testing.T) {
	tt := NewTerraformTool("")
	if tt.binaryPath != "terraform" {
		t.Errorf("expected default binary %q, got %q", "terraform", tt.binaryPath)
	}
}

func TestTerraformToolCustomBinary(t *testing.T) {
	tt := NewTerraformTool("tofu")
	if tt.binaryPath != "tofu" {
		t.Errorf("expected custom binary %q, got %q", "tofu", tt.binaryPath)
	}
}

func TestTerraformToolIsDangerous(t *testing.T) {
	tt := NewTerraformTool("")

	tests := []struct {
		subcmd    string
		dangerous bool
	}{
		{"apply", true},
		{"destroy", true},
		{"import", true},
		{"plan", false},
		{"show", false},
		{"init", false},
		{"state", false},
	}

	for _, tc := range tests {
		if got := tt.IsDangerous(tc.subcmd); got != tc.dangerous {
			t.Errorf("IsDangerous(%q) = %v, want %v", tc.subcmd, got, tc.dangerous)
		}
	}
}

func TestTerraformToolDetectProject(t *testing.T) {
	tt := NewTerraformTool("")

	// Create temp dir with .tf file
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("resource {}"), 0644); err != nil {
		t.Fatal(err)
	}

	if !tt.DetectProject(dir) {
		t.Error("expected DetectProject to return true for directory with .tf file")
	}

	// Empty directory
	emptyDir := t.TempDir()
	if tt.DetectProject(emptyDir) {
		t.Error("expected DetectProject to return false for empty directory")
	}
}

func TestTerraformToolDetectProjectTerraformDir(t *testing.T) {
	tt := NewTerraformTool("")

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".terraform"), 0755); err != nil {
		t.Fatal(err)
	}

	if !tt.DetectProject(dir) {
		t.Error("expected DetectProject to return true for directory with .terraform/")
	}
}

func TestTerraformToolParsePlan(t *testing.T) {
	tt := NewTerraformTool("")

	planJSON := `{
		"format_version": "1.2",
		"terraform_version": "1.7.0",
		"resource_changes": [
			{
				"address": "aws_instance.web",
				"type": "aws_instance",
				"name": "web",
				"provider_name": "registry.terraform.io/hashicorp/aws",
				"change": {
					"actions": ["create"],
					"before": null,
					"after": {"ami": "ami-12345"}
				}
			},
			{
				"address": "aws_s3_bucket.data",
				"type": "aws_s3_bucket",
				"name": "data",
				"provider_name": "registry.terraform.io/hashicorp/aws",
				"change": {
					"actions": ["delete"],
					"before": {"bucket": "my-bucket"},
					"after": null
				}
			},
			{
				"address": "aws_db_instance.primary",
				"type": "aws_db_instance",
				"name": "primary",
				"provider_name": "registry.terraform.io/hashicorp/aws",
				"change": {
					"actions": ["delete", "create"],
					"before": {"id": "old"},
					"after": {"id": "new"}
				}
			},
			{
				"address": "aws_security_group.allow_tls",
				"type": "aws_security_group",
				"name": "allow_tls",
				"provider_name": "registry.terraform.io/hashicorp/aws",
				"change": {
					"actions": ["update"],
					"before": {"ingress": []},
					"after": {"ingress": [{"cidr": "10.0.0.0/8"}]}
				}
			}
		]
	}`

	plan, err := tt.ParsePlan([]byte(planJSON))
	if err != nil {
		t.Fatalf("ParsePlan error: %v", err)
	}

	if plan.Tool != ToolTerraform {
		t.Errorf("expected tool %q, got %q", ToolTerraform, plan.Tool)
	}

	if len(plan.ResourceChanges) != 4 {
		t.Fatalf("expected 4 changes, got %d", len(plan.ResourceChanges))
	}

	tests := []struct {
		idx      int
		address  string
		resType  string
		action   Action
		provider string
	}{
		{0, "aws_instance.web", "aws_instance", ActionCreate, "registry.terraform.io/hashicorp/aws"},
		{1, "aws_s3_bucket.data", "aws_s3_bucket", ActionDelete, "registry.terraform.io/hashicorp/aws"},
		{2, "aws_db_instance.primary", "aws_db_instance", ActionReplace, "registry.terraform.io/hashicorp/aws"},
		{3, "aws_security_group.allow_tls", "aws_security_group", ActionUpdate, "registry.terraform.io/hashicorp/aws"},
	}

	for _, tc := range tests {
		c := plan.ResourceChanges[tc.idx]
		if c.Address != tc.address {
			t.Errorf("[%d] address: expected %q, got %q", tc.idx, tc.address, c.Address)
		}
		if c.ResourceType != tc.resType {
			t.Errorf("[%d] type: expected %q, got %q", tc.idx, tc.resType, c.ResourceType)
		}
		if c.Action != tc.action {
			t.Errorf("[%d] action: expected %q, got %q", tc.idx, tc.action, c.Action)
		}
		if c.Provider != tc.provider {
			t.Errorf("[%d] provider: expected %q, got %q", tc.idx, tc.provider, c.Provider)
		}
	}

	// Verify RawJSON is preserved
	if plan.RawJSON == nil {
		t.Error("expected RawJSON to be set")
	}
}

func TestTerraformToolParsePlanFromFixture(t *testing.T) {
	tt := NewTerraformTool("")

	data, err := os.ReadFile("../../policies/testdata/plan_safe_create/plan.json")
	if err != nil {
		t.Skipf("skipping fixture test: %v", err)
	}

	plan, err := tt.ParsePlan(data)
	if err != nil {
		t.Fatalf("ParsePlan error: %v", err)
	}

	if plan.Tool != ToolTerraform {
		t.Errorf("expected tool %q, got %q", ToolTerraform, plan.Tool)
	}

	if len(plan.ResourceChanges) == 0 {
		t.Error("expected resource changes from fixture")
	}

	// All changes in safe-create should be creates
	for _, c := range plan.ResourceChanges {
		if c.Action != ActionCreate {
			t.Errorf("expected all actions to be create, got %q for %s", c.Action, c.Address)
		}
	}
}

func TestTerraformToolParsePlanInvalid(t *testing.T) {
	tt := NewTerraformTool("")

	_, err := tt.ParsePlan([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestTerraformToolParsePlanEmpty(t *testing.T) {
	tt := NewTerraformTool("")

	plan, err := tt.ParsePlan([]byte(`{"format_version":"1.2","resource_changes":[]}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.ResourceChanges) != 0 {
		t.Errorf("expected 0 changes, got %d", len(plan.ResourceChanges))
	}
}

func TestTerraformPrimaryAction(t *testing.T) {
	tests := []struct {
		actions  []string
		expected Action
	}{
		{nil, ActionNoOp},
		{[]string{}, ActionNoOp},
		{[]string{"create"}, ActionCreate},
		{[]string{"update"}, ActionUpdate},
		{[]string{"delete"}, ActionDelete},
		{[]string{"read"}, ActionRead},
		{[]string{"delete", "create"}, ActionReplace},
		{[]string{"create", "delete"}, ActionReplace},
		{[]string{"no-op"}, ActionNoOp},
	}

	for _, tc := range tests {
		got := TerraformPrimaryAction(tc.actions)
		if got != tc.expected {
			t.Errorf("TerraformPrimaryAction(%v) = %q, want %q", tc.actions, got, tc.expected)
		}
	}
}

func TestStripDangerousArgs(t *testing.T) {
	args := []string{"apply", "--auto-approve", "-input=false", "--force", "plan.tf"}
	got := stripDangerousArgs(args)

	expected := []string{"apply", "-input=false", "plan.tf"}
	if len(got) != len(expected) {
		t.Fatalf("expected %d args, got %d: %v", len(expected), len(got), got)
	}
	for i, v := range expected {
		if got[i] != v {
			t.Errorf("arg[%d]: expected %q, got %q", i, v, got[i])
		}
	}
}

func TestParseTerraformApplyOutput(t *testing.T) {
	tests := []struct {
		output    string
		added     int
		changed   int
		destroyed int
	}{
		{
			"Apply complete! Resources: 2 added, 1 changed, 3 destroyed.",
			2, 1, 3,
		},
		{
			"some other output\nApply complete! Resources: 0 added, 0 changed, 0 destroyed.\ndone",
			0, 0, 0,
		},
		{
			"no apply output here",
			0, 0, 0,
		},
	}

	for _, tc := range tests {
		a, c, d := ParseTerraformApplyOutput(tc.output)
		if a != tc.added || c != tc.changed || d != tc.destroyed {
			t.Errorf("ParseTerraformApplyOutput(%q) = (%d,%d,%d), want (%d,%d,%d)",
				tc.output, a, c, d, tc.added, tc.changed, tc.destroyed)
		}
	}
}

func TestNormalizedPlanSerializationRoundTrip(t *testing.T) {
	tt := NewTerraformTool("")
	planJSON := `{
		"format_version": "1.2",
		"terraform_version": "1.7.0",
		"resource_changes": [{
			"address": "aws_instance.web",
			"type": "aws_instance",
			"name": "web",
			"provider_name": "registry.terraform.io/hashicorp/aws",
			"change": {
				"actions": ["create"],
				"before": null,
				"after": {"ami": "ami-12345"}
			}
		}]
	}`

	plan, err := tt.ParsePlan([]byte(planJSON))
	if err != nil {
		t.Fatalf("ParsePlan error: %v", err)
	}

	serialized, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var deserialized NormalizedPlan
	if err := json.Unmarshal(serialized, &deserialized); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if deserialized.Tool != plan.Tool {
		t.Errorf("tool mismatch: %q vs %q", deserialized.Tool, plan.Tool)
	}
	if len(deserialized.ResourceChanges) != len(plan.ResourceChanges) {
		t.Errorf("changes count mismatch: %d vs %d", len(deserialized.ResourceChanges), len(plan.ResourceChanges))
	}
}
