package tool

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKubectlToolName(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{})
	if k.Name() != ToolKubectl {
		t.Errorf("expected %q, got %q", ToolKubectl, k.Name())
	}
}

func TestKubectlToolDefaultBinary(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{})
	if k.binaryPath != "kubectl" {
		t.Errorf("expected default binary %q, got %q", "kubectl", k.binaryPath)
	}
}

func TestKubectlToolCustomOpts(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{
		BinaryPath: "/usr/local/bin/kubectl",
		Context:    "staging",
		Namespace:  "web",
		DryRunMode: "client",
	})
	if k.binaryPath != "/usr/local/bin/kubectl" {
		t.Errorf("unexpected binary: %s", k.binaryPath)
	}
	if k.context != "staging" {
		t.Errorf("unexpected context: %s", k.context)
	}
	if k.namespace != "web" {
		t.Errorf("unexpected namespace: %s", k.namespace)
	}
	if k.dryRunMode != "client" {
		t.Errorf("unexpected dryRunMode: %s", k.dryRunMode)
	}
}

func TestKubectlToolIsDangerous(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{})

	tests := []struct {
		subcmd    string
		dangerous bool
	}{
		{"apply", true},
		{"delete", true},
		{"replace", true},
		{"patch", true},
		{"scale", true},
		{"drain", true},
		{"cordon", true},
		{"taint", true},
		{"get", false},
		{"describe", false},
		{"logs", false},
		{"port-forward", false},
	}

	for _, tc := range tests {
		if got := k.IsDangerous(tc.subcmd); got != tc.dangerous {
			t.Errorf("IsDangerous(%q) = %v, want %v", tc.subcmd, got, tc.dangerous)
		}
	}
}

func TestKubectlToolDetectProject(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{})

	// Directory with K8s manifests
	dir := t.TempDir()
	manifest := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
`
	os.WriteFile(filepath.Join(dir, "deploy.yaml"), []byte(manifest), 0644)

	if !k.DetectProject(dir) {
		t.Error("expected DetectProject to return true for directory with K8s manifests")
	}

	// Empty directory
	emptyDir := t.TempDir()
	if k.DetectProject(emptyDir) {
		t.Error("expected DetectProject to return false for empty directory")
	}
}

func TestKubectlToolDetectProjectKustomization(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{})

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kustomization.yaml"), []byte("resources:\n- deploy.yaml\n"), 0644)

	if !k.DetectProject(dir) {
		t.Error("expected DetectProject to return true for directory with kustomization.yaml")
	}
}

func TestKubectlToolParsePlan(t *testing.T) {
	k := NewKubectlTool(KubectlOpts{})

	data := `{
		"kind": "List",
		"apiVersion": "v1",
		"items": [
			{
				"apiVersion": "apps/v1",
				"kind": "Deployment",
				"metadata": {"name": "nginx", "namespace": "web"}
			},
			{
				"apiVersion": "v1",
				"kind": "Service",
				"metadata": {"name": "nginx-svc", "namespace": "web"}
			}
		]
	}`

	plan, err := k.ParsePlan([]byte(data))
	if err != nil {
		t.Fatalf("ParsePlan error: %v", err)
	}

	if plan.Tool != ToolKubectl {
		t.Errorf("expected tool %q, got %q", ToolKubectl, plan.Tool)
	}

	if len(plan.ResourceChanges) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(plan.ResourceChanges))
	}

	if plan.ResourceChanges[0].Address != "web/Deployment/nginx" {
		t.Errorf("unexpected address: %s", plan.ResourceChanges[0].Address)
	}
	if plan.ResourceChanges[0].ResourceType != "apps/Deployment" {
		t.Errorf("unexpected type: %s", plan.ResourceChanges[0].ResourceType)
	}
	if plan.ResourceChanges[0].Provider != "kubernetes" {
		t.Errorf("unexpected provider: %s", plan.ResourceChanges[0].Provider)
	}
	if plan.ResourceChanges[1].Address != "web/Service/nginx-svc" {
		t.Errorf("unexpected address: %s", plan.ResourceChanges[1].Address)
	}
}

func TestKubectlToolContextArgs(t *testing.T) {
	tests := []struct {
		opts     KubectlOpts
		expected []string
	}{
		{KubectlOpts{}, nil},
		{KubectlOpts{Context: "prod"}, []string{"--context=prod"}},
		{KubectlOpts{Namespace: "web"}, []string{"--namespace=web"}},
		{KubectlOpts{Context: "prod", Namespace: "web"}, []string{"--context=prod", "--namespace=web"}},
	}

	for _, tc := range tests {
		k := NewKubectlTool(tc.opts)
		got := k.contextArgs()
		if len(got) != len(tc.expected) {
			t.Errorf("contextArgs() = %v, want %v", got, tc.expected)
			continue
		}
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Errorf("contextArgs()[%d] = %q, want %q", i, got[i], tc.expected[i])
			}
		}
	}
}

func TestParseKubectlApplyOutput(t *testing.T) {
	output := `deployment.apps/nginx created
service/nginx-svc configured
configmap/app-config configured
`

	created, configured := parseKubectlApplyOutput(output)
	if created != 1 {
		t.Errorf("expected 1 created, got %d", created)
	}
	if configured != 2 {
		t.Errorf("expected 2 configured, got %d", configured)
	}
}
