package tool

import (
	"encoding/json"
	"testing"
)

func TestToolName(t *testing.T) {
	if ToolTerraform != "terraform" {
		t.Errorf("expected %q, got %q", "terraform", ToolTerraform)
	}
	if ToolKubectl != "kubectl" {
		t.Errorf("expected %q, got %q", "kubectl", ToolKubectl)
	}
}

func TestAction(t *testing.T) {
	actions := []Action{ActionCreate, ActionUpdate, ActionDelete, ActionReplace, ActionRead, ActionNoOp}
	expected := []string{"create", "update", "delete", "replace", "read", "no-op"}

	for i, a := range actions {
		if string(a) != expected[i] {
			t.Errorf("expected %q, got %q", expected[i], a)
		}
	}
}

func TestNormalizedPlanJSON(t *testing.T) {
	plan := NormalizedPlan{
		Tool: ToolTerraform,
		ResourceChanges: []NormalizedChange{
			{
				Address:      "aws_instance.web",
				ResourceType: "aws_instance",
				Action:       ActionCreate,
				Provider:     "registry.terraform.io/hashicorp/aws",
				After:        json.RawMessage(`{"ami":"ami-12345"}`),
			},
		},
	}

	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded NormalizedPlan
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Tool != ToolTerraform {
		t.Errorf("expected tool %q, got %q", ToolTerraform, decoded.Tool)
	}
	if len(decoded.ResourceChanges) != 1 {
		t.Fatalf("expected 1 change, got %d", len(decoded.ResourceChanges))
	}
	if decoded.ResourceChanges[0].Address != "aws_instance.web" {
		t.Errorf("expected address %q, got %q", "aws_instance.web", decoded.ResourceChanges[0].Address)
	}
	if decoded.ResourceChanges[0].Action != ActionCreate {
		t.Errorf("expected action %q, got %q", ActionCreate, decoded.ResourceChanges[0].Action)
	}
}

func TestNormalizedChangeFields(t *testing.T) {
	change := NormalizedChange{
		Address:      "default/Deployment/nginx",
		ResourceType: "apps/Deployment",
		Action:       ActionUpdate,
		Provider:     "kubernetes",
		Before:       json.RawMessage(`{"replicas":2}`),
		After:        json.RawMessage(`{"replicas":3}`),
	}

	if change.Address != "default/Deployment/nginx" {
		t.Errorf("unexpected address: %s", change.Address)
	}
	if change.Provider != "kubernetes" {
		t.Errorf("unexpected provider: %s", change.Provider)
	}
}

func TestPlanOptionsDefaults(t *testing.T) {
	opts := PlanOptions{Dir: "/tmp/project"}
	if opts.Dir != "/tmp/project" {
		t.Errorf("unexpected dir: %s", opts.Dir)
	}
	if opts.Vars != nil {
		t.Error("expected nil vars")
	}
}

func TestApplyResult(t *testing.T) {
	result := ApplyResult{
		Success:   true,
		Added:     2,
		Changed:   1,
		Destroyed: 0,
	}
	if !result.Success {
		t.Error("expected success")
	}
	if result.Added != 2 {
		t.Errorf("expected 2 added, got %d", result.Added)
	}
}

func TestValidateNormalizedPlan(t *testing.T) {
	t.Parallel()

	valid := &NormalizedPlan{
		Tool: ToolTerraform,
		ResourceChanges: []NormalizedChange{{
			Address:      "aws_instance.web",
			ResourceType: "aws_instance",
			Action:       ActionCreate,
			Provider:     "aws",
		}},
	}
	if err := ValidateNormalizedPlan(valid); err != nil {
		t.Fatalf("ValidateNormalizedPlan(valid) returned error: %v", err)
	}

	invalid := &NormalizedPlan{
		Tool: ToolKubectl,
		ResourceChanges: []NormalizedChange{{
			Address:      "default/Deployment/demo",
			ResourceType: "Deployment",
			Action:       Action("explode"),
			Provider:     "kubernetes",
		}},
	}
	if err := ValidateNormalizedPlan(invalid); err == nil {
		t.Fatal("expected invalid normalized plan to be rejected")
	}
}
