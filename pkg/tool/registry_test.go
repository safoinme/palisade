package tool

import (
	"context"
	"testing"
)

// mockTool implements Tool for testing.
type mockTool struct {
	name      ToolName
	detectDir string
}

func (m *mockTool) Name() ToolName                                        { return m.name }
func (m *mockTool) Plan(_ context.Context, _ PlanOptions) ([]byte, string, error) { return nil, "", nil }
func (m *mockTool) Apply(_ context.Context, _ ApplyOptions) (*ApplyResult, error) { return nil, nil }
func (m *mockTool) ParsePlan(_ []byte) (*NormalizedPlan, error)           { return nil, nil }
func (m *mockTool) StatePull(_ context.Context, _ string) ([]byte, error) { return nil, nil }
func (m *mockTool) IsDangerous(_ string) bool                             { return false }
func (m *mockTool) DetectProject(dir string) bool                         { return dir == m.detectDir }

func TestRegistryRegisterAndGet(t *testing.T) {
	reg := NewRegistry()
	tf := &mockTool{name: ToolTerraform}

	reg2 := reg.Register(tf)

	// Original registry should not have the tool
	_, err := reg.Get(ToolTerraform)
	if err == nil {
		t.Error("expected error from original registry")
	}

	// New registry should have it
	got, err := reg2.Get(ToolTerraform)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name() != ToolTerraform {
		t.Errorf("expected %q, got %q", ToolTerraform, got.Name())
	}
}

func TestRegistryGetNotFound(t *testing.T) {
	reg := NewRegistry()
	_, err := reg.Get(ToolKubectl)
	if err == nil {
		t.Error("expected error for unregistered tool")
	}
}

func TestRegistryDetect(t *testing.T) {
	reg := NewRegistry()
	tf := &mockTool{name: ToolTerraform, detectDir: "/tf-project"}
	k8s := &mockTool{name: ToolKubectl, detectDir: "/k8s-project"}

	reg = reg.Register(tf).Register(k8s)

	got, err := reg.Detect("/tf-project")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name() != ToolTerraform {
		t.Errorf("expected %q, got %q", ToolTerraform, got.Name())
	}

	got, err = reg.Detect("/k8s-project")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name() != ToolKubectl {
		t.Errorf("expected %q, got %q", ToolKubectl, got.Name())
	}
}

func TestRegistryDetectNoMatch(t *testing.T) {
	reg := NewRegistry()
	tf := &mockTool{name: ToolTerraform, detectDir: "/tf-project"}
	reg = reg.Register(tf)

	_, err := reg.Detect("/unknown")
	if err == nil {
		t.Error("expected error for undetected directory")
	}
}

func TestRegistryAll(t *testing.T) {
	reg := NewRegistry()
	tf := &mockTool{name: ToolTerraform}
	k8s := &mockTool{name: ToolKubectl}

	reg = reg.Register(tf).Register(k8s)

	all := reg.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(all))
	}
	if all[0].Name() != ToolTerraform {
		t.Errorf("expected first tool %q, got %q", ToolTerraform, all[0].Name())
	}
	if all[1].Name() != ToolKubectl {
		t.Errorf("expected second tool %q, got %q", ToolKubectl, all[1].Name())
	}
}

func TestRegistryRegisterDuplicate(t *testing.T) {
	reg := NewRegistry()
	tf1 := &mockTool{name: ToolTerraform, detectDir: "/a"}
	tf2 := &mockTool{name: ToolTerraform, detectDir: "/b"}

	reg = reg.Register(tf1).Register(tf2)

	all := reg.All()
	if len(all) != 1 {
		t.Fatalf("expected 1 tool after duplicate register, got %d", len(all))
	}

	// Should use the latest registration
	got, _ := reg.Get(ToolTerraform)
	if !got.DetectProject("/b") {
		t.Error("expected latest registration to win")
	}
}

func TestRegistryImmutability(t *testing.T) {
	reg1 := NewRegistry()
	tf := &mockTool{name: ToolTerraform}
	reg2 := reg1.Register(tf)

	// reg1 should still be empty
	if len(reg1.All()) != 0 {
		t.Error("original registry was mutated")
	}
	if len(reg2.All()) != 1 {
		t.Error("new registry should have 1 tool")
	}
}
