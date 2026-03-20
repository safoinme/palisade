package tool

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindManifests(t *testing.T) {
	dir := t.TempDir()

	// Create a valid K8s manifest
	manifest := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
`
	os.WriteFile(filepath.Join(dir, "deploy.yaml"), []byte(manifest), 0644)
	os.WriteFile(filepath.Join(dir, "service.yml"), []byte(manifest), 0644)
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not a manifest"), 0644)
	os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("# just a comment\nfoo: bar\n"), 0644)

	manifests, err := FindManifests(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(manifests) != 2 {
		t.Errorf("expected 2 manifests, got %d: %v", len(manifests), manifests)
	}
}

func TestFindManifestsEmptyDir(t *testing.T) {
	dir := t.TempDir()
	manifests, err := FindManifests(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(manifests) != 0 {
		t.Errorf("expected 0 manifests, got %d", len(manifests))
	}
}

func TestFindManifestsInvalidDir(t *testing.T) {
	_, err := FindManifests("/nonexistent/dir")
	if err == nil {
		t.Error("expected error for nonexistent directory")
	}
}

func TestIsKubernetesManifest(t *testing.T) {
	dir := t.TempDir()

	valid := `apiVersion: v1
kind: Service
metadata:
  name: my-svc
`
	invalid := `foo: bar
baz: qux
`
	validPath := filepath.Join(dir, "valid.yaml")
	invalidPath := filepath.Join(dir, "invalid.yaml")
	os.WriteFile(validPath, []byte(valid), 0644)
	os.WriteFile(invalidPath, []byte(invalid), 0644)

	if !IsKubernetesManifest(validPath) {
		t.Error("expected valid manifest to be detected")
	}
	if IsKubernetesManifest(invalidPath) {
		t.Error("expected invalid manifest to not be detected")
	}
	if IsKubernetesManifest("/nonexistent") {
		t.Error("expected nonexistent file to return false")
	}
}

func TestParseDryRunOutputSingleItem(t *testing.T) {
	data := `{
		"apiVersion": "apps/v1",
		"kind": "Deployment",
		"metadata": {
			"name": "nginx",
			"namespace": "web"
		}
	}`

	changes, err := ParseDryRunOutput([]byte(data), ActionCreate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(changes))
	}

	c := changes[0]
	if c.Address != "web/Deployment/nginx" {
		t.Errorf("expected address %q, got %q", "web/Deployment/nginx", c.Address)
	}
	if c.ResourceType != "apps/Deployment" {
		t.Errorf("expected type %q, got %q", "apps/Deployment", c.ResourceType)
	}
	if c.Action != ActionCreate {
		t.Errorf("expected action %q, got %q", ActionCreate, c.Action)
	}
	if c.Provider != "kubernetes" {
		t.Errorf("expected provider %q, got %q", "kubernetes", c.Provider)
	}
	if c.After == nil {
		t.Error("expected After to be set for create")
	}
	if c.Before != nil {
		t.Error("expected Before to be nil for create")
	}
}

func TestParseDryRunOutputList(t *testing.T) {
	data := `{
		"kind": "List",
		"apiVersion": "v1",
		"items": [
			{
				"apiVersion": "v1",
				"kind": "Service",
				"metadata": {"name": "svc1", "namespace": "prod"}
			},
			{
				"apiVersion": "apps/v1",
				"kind": "Deployment",
				"metadata": {"name": "deploy1", "namespace": "prod"}
			}
		]
	}`

	changes, err := ParseDryRunOutput([]byte(data), ActionUpdate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(changes) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(changes))
	}

	if changes[0].Address != "prod/Service/svc1" {
		t.Errorf("unexpected address: %s", changes[0].Address)
	}
	if changes[0].ResourceType != "Service" {
		t.Errorf("unexpected type: %s", changes[0].ResourceType)
	}
	if changes[1].Address != "prod/Deployment/deploy1" {
		t.Errorf("unexpected address: %s", changes[1].Address)
	}
}

func TestParseDryRunOutputDefaultNamespace(t *testing.T) {
	data := `{
		"apiVersion": "v1",
		"kind": "ConfigMap",
		"metadata": {"name": "myconfig"}
	}`

	changes, err := ParseDryRunOutput([]byte(data), ActionCreate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if changes[0].Address != "default/ConfigMap/myconfig" {
		t.Errorf("expected default namespace, got %q", changes[0].Address)
	}
}

func TestParseDryRunOutputDelete(t *testing.T) {
	data := `{
		"apiVersion": "v1",
		"kind": "Namespace",
		"metadata": {"name": "old-ns"}
	}`

	changes, err := ParseDryRunOutput([]byte(data), ActionDelete)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if changes[0].Before == nil {
		t.Error("expected Before to be set for delete")
	}
	if changes[0].After != nil {
		t.Error("expected After to be nil for delete")
	}
}

func TestParseDryRunOutputInvalid(t *testing.T) {
	_, err := ParseDryRunOutput([]byte("not json"), ActionCreate)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}
