package intercept

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/safoinme/palisade/internal/config"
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

func TestGeneratedShimRoutesMutatingCommandsToPalisade(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		tool           string
		args           []string
		wantPalisade   bool
		wantRealMarker string
		wantPaliMarker string
	}{
		{
			name:           "terraform apply",
			tool:           "terraform",
			args:           []string{"apply", "-auto-approve", "plan.tfplan"},
			wantPalisade:   true,
			wantPaliMarker: "apply -auto-approve plan.tfplan",
		},
		{
			name:           "terraform plan passthrough",
			tool:           "terraform",
			args:           []string{"plan", "-out=tfplan"},
			wantRealMarker: "terraform plan -out=tfplan",
		},
		{
			name:           "terraform unsupported passthrough",
			tool:           "terraform",
			args:           []string{"fmt", "-check"},
			wantRealMarker: "terraform fmt -check",
		},
		{
			name:           "kubectl delete",
			tool:           "kubectl",
			args:           []string{"delete", "deployment", "demo"},
			wantPalisade:   true,
			wantPaliMarker: "delete deployment demo",
		},
		{
			name:           "kubectl get passthrough",
			tool:           "kubectl",
			args:           []string{"get", "pods"},
			wantRealMarker: "kubectl get pods",
		},
		{
			name:           "kubectl unsupported passthrough",
			tool:           "kubectl",
			args:           []string{"version"},
			wantRealMarker: "kubectl version",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			shimDir := filepath.Join(dir, "shim")
			realDir := filepath.Join(dir, "real")
			palisadeLog := filepath.Join(dir, "palisade.log")
			realLog := filepath.Join(dir, "real.log")
			palisadeBin := writeExecutable(t, dir, "palisade", `#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "${PALISADE_LOG}"
`)

			writeExecutable(t, realDir, tc.tool, `#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$0 $*" >> "${REAL_LOG}"
`)

			shimScript := GenerateShimScript(tc.tool, palisadeBin)
			shimPath := writeExecutable(t, shimDir, tc.tool, shimScript)

			envPath := strings.Join([]string{shimDir, realDir, os.Getenv("PATH")}, string(os.PathListSeparator))
			cmd := exec.Command(shimPath, tc.args...)
			cmd.Env = append(filteredEnv(os.Environ(), "PATH", "PALISADE_LOG", "REAL_LOG"),
				"PATH="+envPath,
				"PALISADE_LOG="+palisadeLog,
				"REAL_LOG="+realLog,
			)

			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("running shim %s %v: %v\n%s", tc.tool, tc.args, err, string(out))
			}

			paliContents := readLogFile(t, palisadeLog)
			realContents := readLogFile(t, realLog)

			if tc.wantPalisade {
				if !strings.Contains(paliContents, tc.wantPaliMarker) {
					t.Fatalf("expected palisade log to contain %q, got %q", tc.wantPaliMarker, paliContents)
				}
				if realContents != "" {
					t.Fatalf("expected real binary not to run, got %q", realContents)
				}
				return
			}

			if !strings.Contains(realContents, tc.wantRealMarker) {
				t.Fatalf("expected real binary log to contain %q, got %q", tc.wantRealMarker, realContents)
			}
			if paliContents != "" {
				t.Fatalf("expected palisade not to run, got %q", paliContents)
			}
		})
	}
}

func writeExecutable(t *testing.T, dir, name, contents string) string {
	t.Helper()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("creating dir %q: %v", dir, err)
	}

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(contents), 0o755); err != nil {
		t.Fatalf("writing executable %q: %v", path, err)
	}
	return path
}

func readLogFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatalf("reading log file %q: %v", path, err)
	}
	return string(data)
}

func filteredEnv(env []string, keys ...string) []string {
	skip := make(map[string]bool, len(keys))
	for _, key := range keys {
		skip[key+"="] = true
	}

	filtered := make([]string, 0, len(env))
	for _, entry := range env {
		keep := true
		for prefix := range skip {
			if strings.HasPrefix(entry, prefix) {
				keep = false
				break
			}
		}
		if keep {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

// --- Hook handler tests ---

func newTestServer() *HookServer {
	cfg := &config.Config{}
	return NewHookServer(cfg)
}

func postHook(t *testing.T, srv *HookServer, tool, command string) hookResponse {
	t.Helper()
	input, _ := json.Marshal(bashInput{Command: command})
	body, _ := json.Marshal(hookRequest{Tool: tool, Input: input})
	req := httptest.NewRequest(http.MethodPost, "/hooks/claude-code", bytes.NewReader(body))
	resp := httptest.NewRecorder()
	srv.Handler().ServeHTTP(resp, req)
	var hr hookResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return hr
}

func TestHook_TerraformApply_Denied(t *testing.T) {
	srv := newTestServer()
	hr := postHook(t, srv, "Bash", "terraform apply")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
	if hr.Message == "" {
		t.Fatal("expected non-empty deny message")
	}
}

func TestHook_TerraformDestroy_Denied(t *testing.T) {
	srv := newTestServer()
	hr := postHook(t, srv, "Bash", "terraform destroy --auto-approve")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
}

func TestHook_TerraformImport_Denied(t *testing.T) {
	srv := newTestServer()
	hr := postHook(t, srv, "Bash", "terraform import aws_instance.foo i-123")
	if hr.PermissionDecision != "deny" {
		t.Fatalf("expected deny, got %s", hr.PermissionDecision)
	}
}

func TestHook_TerraformPlan_Rewritten(t *testing.T) {
	srv := newTestServer()
	hr := postHook(t, srv, "Bash", "terraform plan")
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
	hr := postHook(t, srv, "Bash", "palisade plan --dir .")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
}

func TestHook_OtherCommand_Allowed(t *testing.T) {
	srv := newTestServer()
	hr := postHook(t, srv, "Bash", "ls -la")
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow, got %s", hr.PermissionDecision)
	}
}

func TestHook_NonBashTool_Allowed(t *testing.T) {
	srv := newTestServer()

	body, _ := json.Marshal(hookRequest{Tool: "Read", Input: json.RawMessage(`{"path":"/tmp/foo"}`)})
	req := httptest.NewRequest(http.MethodPost, "/hooks/claude-code", bytes.NewReader(body))
	resp := httptest.NewRecorder()
	srv.Handler().ServeHTTP(resp, req)
	var hr hookResponse
	json.NewDecoder(resp.Body).Decode(&hr)
	if hr.PermissionDecision != "allow" {
		t.Fatalf("expected allow for non-Bash tool, got %s", hr.PermissionDecision)
	}
}

func TestHook_ClaudeHTTPPayload_Denied(t *testing.T) {
	srv := newTestServer()

	req := httptest.NewRequest(http.MethodPost, "/hooks/claude-code", strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"kubectl delete deployment demo"}}`))
	resp := httptest.NewRecorder()
	srv.Handler().ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	var payload map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	hookOutput, ok := payload["hookSpecificOutput"].(map[string]interface{})
	if !ok {
		t.Fatalf("missing hookSpecificOutput: %#v", payload)
	}
	if hookOutput["permissionDecision"] != "deny" {
		t.Fatalf("permissionDecision = %v, want deny", hookOutput["permissionDecision"])
	}
}

func TestHook_InvalidJSON(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/hooks/claude-code", strings.NewReader("{invalid"))
	resp := httptest.NewRecorder()
	srv.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
}

func TestHealth(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp := httptest.NewRecorder()
	srv.Handler().ServeHTTP(resp, req)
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
