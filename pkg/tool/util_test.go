package tool

import (
	"encoding/json"
	"testing"
)

func TestBuildPolicyInputForKubectlUsesNormalizedResourceChanges(t *testing.T) {
	t.Parallel()

	normalized := &NormalizedPlan{
		Tool: ToolKubectl,
		ResourceChanges: []NormalizedChange{{
			Address:      "default/Deployment/demo",
			ResourceType: "Deployment",
			Action:       ActionUpdate,
			Provider:     "kubernetes",
		}},
	}

	input, err := BuildPolicyInput([]byte(`{"kind":"List","items":[]}`), ToolKubectl, normalized)
	if err != nil {
		t.Fatalf("BuildPolicyInput: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(input, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}

	if payload["tool"] != "kubectl" {
		t.Fatalf("tool = %v, want kubectl", payload["tool"])
	}

	resourceChanges, ok := payload["resource_changes"].([]any)
	if !ok || len(resourceChanges) != 1 {
		t.Fatalf("expected one normalized resource change, got %#v", payload["resource_changes"])
	}
}

func TestBuildPolicyInputForTerraformPreservesRawTopLevelFields(t *testing.T) {
	t.Parallel()

	rawPlan := []byte(`{"resource_changes":[{"address":"aws_s3_bucket.logs","type":"aws_s3_bucket","change":{"actions":["create"],"after":{"acl":"private"}}}]}`)
	normalized := &NormalizedPlan{
		Tool: ToolTerraform,
		ResourceChanges: []NormalizedChange{{
			Address:      "aws_s3_bucket.logs",
			ResourceType: "aws_s3_bucket",
			Action:       ActionCreate,
			Provider:     "aws",
		}},
	}

	input, err := BuildPolicyInput(rawPlan, ToolTerraform, normalized)
	if err != nil {
		t.Fatalf("BuildPolicyInput: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(input, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}

	resourceChanges, ok := payload["resource_changes"].([]any)
	if !ok || len(resourceChanges) != 1 {
		t.Fatalf("expected raw resource_changes, got %#v", payload["resource_changes"])
	}

	first, ok := resourceChanges[0].(map[string]any)
	if !ok {
		t.Fatalf("expected first change to be an object, got %#v", resourceChanges[0])
	}
	if _, ok := first["change"]; !ok {
		t.Fatalf("expected terraform raw shape with change.actions, got %#v", first)
	}
}
