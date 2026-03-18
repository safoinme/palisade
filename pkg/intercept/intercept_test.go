package intercept

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/palisade-dev/palisade/internal/config"
)

// --- Command parsing tests ---

func TestParseCommand_TerraformApply(t *testing.T) {
	pc := ParseCommand("terraform apply")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "apply" {
		t.Fatalf("expected subcommand apply, got %s", pc.Subcommand)
	}
}

func TestParseCommand_TerraformPlanWithOutput(t *testing.T) {
	pc := ParseCommand("terraform plan -out=foo")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "plan" {
		t.Fatalf("expected subcommand plan, got %s", pc.Subcommand)
	}
	if v, ok := pc.Flags["-out"]; !ok || v != "foo" {
		t.Fatalf("expected flag -out=foo, got flags %v", pc.Flags)
	}
}

func TestParseCommand_TerraformDestroyAutoApprove(t *testing.T) {
	pc := ParseCommand("terraform destroy --auto-approve")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "destroy" {
		t.Fatalf("expected subcommand destroy, got %s", pc.Subcommand)
	}
	if !pc.IsDangerous {
		t.Fatal("expected IsDangerous=true for --auto-approve")
	}
}

func TestParseCommand_DangerousForceFlag(t *testing.T) {
	pc := ParseCommand("terraform destroy -f")
	if !pc.IsDangerous {
		t.Fatal("expected IsDangerous=true for -f flag")
	}
}

func TestParseCommand_NonTerraform(t *testing.T) {
	pc := ParseCommand("ls -la /tmp")
	if pc.Tool != "ls" {
		t.Fatalf("expected tool ls, got %s", pc.Tool)
	}
	if pc.IsDangerous {
		t.Fatal("expected IsDangerous=false for ls")
	}
}

func TestParseCommand_EmptyString(t *testing.T) {
	pc := ParseCommand("")
	if pc.Tool != "" {
		t.Fatalf("expected empty tool, got %s", pc.Tool)
	}
}

func TestParseCommand_WithPipe(t *testing.T) {
	pc := ParseCommand("terraform plan | tee output.txt")
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "plan" {
		t.Fatalf("expected subcommand plan, got %s", pc.Subcommand)
	}
}

func TestParseCommand_QuotedArguments(t *testing.T) {
	pc := ParseCommand(`terraform apply "my plan.tfplan"`)
	if pc.Tool != "terraform" {
		t.Fatalf("expected tool terraform, got %s", pc.Tool)
	}
	if pc.Subcommand != "apply" {
		t.Fatalf("expected subcommand apply, got %s", pc.Subcommand)
	}
	if len(pc.Args) != 1 || pc.Args[0] != "my plan.tfplan" {
		t.Fatalf("expected args [my plan.tfplan], got %v", pc.Args)
	}
}

func TestParseCommand_TerraformImport(t *testing.T) {
	pc := ParseCommand("terraform import aws_instance.foo i-12345")
	if pc.Subcommand != "import" {
		t.Fatalf("expected subcommand import, got %s", pc.Subcommand)
	}
	if len(pc.Args) != 2 {
		t.Fatalf("expected 2 args, got %d: %v", len(pc.Args), pc.Args)
	}
}

// --- Shim script generation tests ---

func TestGenerateShimScript(t *testing.T) {
	script := GenerateShimScript("terraform", "/usr/local/bin/palisade")
	if !strings.Contains(script, "#!/usr/bin/env bash") {
		t.Fatal("shim missing shebang")
	}
	if !strings.Contains(script, "apply|destroy|import") {
		t.Fatal("shim missing routing for dangerous commands")
	}
	if !strings.Contains(script, "PALISADE_BIN") {
		t.Fatal("shim missing PALISADE_BIN")
	}
	if !strings.Contains(script, "/usr/local/bin/palisade") {
		t.Fatal("shim missing palisade binary path")
	}
	if !strings.Contains(script, "plan)") {
		t.Fatal("shim missing plan passthrough")
	}
}

func TestInstallAndUninstallShims(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")

	if err := InstallShims(binDir); err != nil {
		t.Fatalf("InstallShims failed: %v", err)
	}

	shimPath := filepath.Join(binDir, "terraform")
	info, err := os.Stat(shimPath)
	if err != nil {
		t.Fatalf("shim not created: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatal("shim is not executable")
	}

	if err := UninstallShims(binDir); err != nil {
		t.Fatalf("UninstallShims failed: %v", err)
	}
	if _, err := os.Stat(shimPath); !os.IsNotExist(err) {
		t.Fatal("shim not removed after uninstall")
	}
}

// --- Hook handler tests ---

func newTestServer() *httptest.Server {
	cfg := &config.Config{}
	h := NewHookServer(cfg)
	return httptest.NewServer(h.Handler())
}

func postHook(t *testing.T, url string, tool, command string) hookResponse {
	t.Helper()
	input, _ := json.Marshal(bashInput{Command: command})
	body, _ := json.Marshal(hookRequest{Tool: tool, Input: input})
	resp, err := http.Post(url+"/hooks/claude-code", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	var hr hookResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return hr
}

func TestHook_TerraformApply_Denied(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform apply")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
	if hr.Message == "" {
		t.Fatal("expected non-empty deny message")
	}
}

func TestHook_TerraformDestroy_Denied(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform destroy --auto-approve")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
}

func TestHook_TerraformImport_Denied(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform import aws_instance.foo i-123")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
}

func TestHook_TerraformPlan_Rewritten(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "terraform plan")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
	if hr.UpdatedInput == nil {
		t.Fatal("expected updatedInput for plan rewrite")
	}
	// Verify the rewritten command
	updated, ok := hr.UpdatedInput.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected updatedInput type: %T", hr.UpdatedInput)
	}
	if cmd, ok := updated["command"].(string); !ok || cmd != "palisade plan --dir ." {
		t.Fatalf("expected rewritten command 'palisade plan --dir .', got %v", updated["command"])
	}
}

func TestHook_PalisadeCommand_Allowed(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "palisade plan --dir .")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
}

func TestHook_OtherCommand_Allowed(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	hr := postHook(t, srv.URL, "Bash", "ls -la")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
}

func TestHook_NonBashTool_Allowed(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	body, _ := json.Marshal(hookRequest{Tool: "Read", Input: json.RawMessage(`{"path":"/tmp/foo"}`)})
	resp, err := http.Post(srv.URL+"/hooks/claude-code", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	var hr hookResponse
	json.NewDecoder(resp.Body).Decode(&hr)
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow for non-Bash tool, got %s", hr.PermissionDecision)
	}
}

func TestHook_InvalidJSON(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/hooks/claude-code", "application/json", strings.NewReader("{invalid"))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestHealth(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()
	var hr healthResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if hr.Status != "ok" {
		t.Fatalf("expected status ok, got %s", hr.Status)
	}
	if hr.Version != "0.1.0" {
		t.Fatalf("expected version 0.1.0, got %s", hr.Version)
	}
}
