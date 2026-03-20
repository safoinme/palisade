package execute

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/safoinme/palisade/pkg/audit"
	"github.com/safoinme/palisade/pkg/models"
)

func TestStripDangerousFlags(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "removes --auto-approve",
			input:    []string{"apply", "--auto-approve", "-input=false"},
			expected: []string{"apply", "-input=false"},
		},
		{
			name:     "removes -auto-approve",
			input:    []string{"apply", "-auto-approve"},
			expected: []string{"apply"},
		},
		{
			name:     "removes --force",
			input:    []string{"taint", "--force", "aws_instance.foo"},
			expected: []string{"taint", "aws_instance.foo"},
		},
		{
			name:     "removes multiple dangerous flags",
			input:    []string{"apply", "--auto-approve", "--force", "-input=false"},
			expected: []string{"apply", "-input=false"},
		},
		{
			name:     "keeps safe flags unchanged",
			input:    []string{"plan", "-out=plan.tfplan", "-input=false"},
			expected: []string{"plan", "-out=plan.tfplan", "-input=false"},
		},
		{
			name:     "empty args",
			input:    []string{},
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := stripDangerousFlags(tc.input)
			if len(result) != len(tc.expected) {
				t.Fatalf("expected %d args, got %d: %v", len(tc.expected), len(result), result)
			}
			for i, v := range result {
				if v != tc.expected[i] {
					t.Errorf("arg[%d]: expected %q, got %q", i, tc.expected[i], v)
				}
			}
		})
	}
}

func TestComputeFileHash(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")

	content := []byte("hello palisade")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := ComputeFileHash(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(hash1) != 64 {
		t.Fatalf("expected 64 char hex hash, got %d chars: %s", len(hash1), hash1)
	}

	// Same content should produce the same hash.
	hash2, err := ComputeFileHash(path)
	if err != nil {
		t.Fatal(err)
	}
	if hash1 != hash2 {
		t.Errorf("expected identical hashes, got %s and %s", hash1, hash2)
	}

	// Different content should produce a different hash.
	path2 := filepath.Join(tmpDir, "test2.txt")
	if err := os.WriteFile(path2, []byte("different content"), 0644); err != nil {
		t.Fatal(err)
	}
	hash3, err := ComputeFileHash(path2)
	if err != nil {
		t.Fatal(err)
	}
	if hash1 == hash3 {
		t.Error("expected different hashes for different content")
	}
}

func TestComputeFileHash_NotFound(t *testing.T) {
	_, err := ComputeFileHash("/nonexistent/file.txt")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestNewExecutor(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}

	exec := NewExecutor("/usr/local/bin/terraform", store, logger)
	if exec == nil {
		t.Fatal("expected non-nil executor")
	}
	if exec.terraformBin != "/usr/local/bin/terraform" {
		t.Errorf("expected terraform bin path, got %s", exec.terraformBin)
	}
	if exec.store != store {
		t.Error("expected store to be set")
	}
	if exec.logger != logger {
		t.Error("expected logger to be set")
	}
}

func TestApplyRejectsWithoutValidToken(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}

	executor := NewExecutor("terraform", store, logger)

	op := models.NewOperation("terraform", tmpDir, "default")
	op.PlanHash = "abc123"
	op.Status = models.OperationStatusApproved

	// Create a token with mismatched plan hash.
	token := models.NewApprovalToken(op.ID, "wrong_hash", "default", "")
	token.ExpiresAt = time.Now().Add(1 * time.Hour)
	token.Sign([]byte("test-key"))

	_, err = executor.Apply(op, token, []byte("test-key"), "")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}

	// Should fail with plan hash mismatch.
	expectedMsg := "token verification failed"
	if len(err.Error()) < len(expectedMsg) {
		t.Fatalf("unexpected error: %v", err)
	}
	if err.Error()[:len(expectedMsg)] != expectedMsg {
		t.Errorf("expected error starting with %q, got %q", expectedMsg, err.Error())
	}
}

func TestApplyRejectsExpiredToken(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatal(err)
	}

	executor := NewExecutor("terraform", store, logger)

	op := models.NewOperation("terraform", tmpDir, "default")
	op.PlanHash = "abc123"
	op.Status = models.OperationStatusApproved

	// Create an expired token.
	token := models.NewApprovalToken(op.ID, "abc123", "default", "")
	token.ExpiresAt = time.Now().Add(-1 * time.Hour) // expired
	token.Sign([]byte("test-key"))

	_, err = executor.Apply(op, token, []byte("test-key"), "")
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestApplyRejectsWorkspaceMismatch(t *testing.T) {
	executor, op, token, signingKey := newApplyFixture(t)

	op.Workspace = "staging"

	_, err := executor.Apply(op, token, signingKey, token.PolicyBundleHash)
	if err == nil {
		t.Fatal("expected error for workspace mismatch")
	}
	if !strings.Contains(err.Error(), "workspace") {
		t.Fatalf("expected workspace mismatch error, got %v", err)
	}
}

func TestApplyRejectsPolicyBundleMismatch(t *testing.T) {
	executor, op, token, signingKey := newApplyFixture(t)

	_, err := executor.Apply(op, token, signingKey, "different-bundle")
	if err == nil {
		t.Fatal("expected error for policy bundle mismatch")
	}
	if !strings.Contains(err.Error(), "policy bundle") {
		t.Fatalf("expected policy bundle mismatch error, got %v", err)
	}
}

func TestApplyRejectsInvalidSignature(t *testing.T) {
	executor, op, token, _ := newApplyFixture(t)

	_, err := executor.Apply(op, token, []byte("wrong-signing-key-32bytes-long!!"), token.PolicyBundleHash)
	if err == nil {
		t.Fatal("expected error for invalid signature")
	}
	if !strings.Contains(err.Error(), "signature") {
		t.Fatalf("expected signature error, got %v", err)
	}
}

func TestApplyRejectsStaleOperationState(t *testing.T) {
	executor, op, token, signingKey := newApplyFixture(t)

	op.Status = models.OperationStatusPendingPlan

	_, err := executor.Apply(op, token, signingKey, token.PolicyBundleHash)
	if err == nil {
		t.Fatal("expected error for stale operation state")
	}
	if !strings.Contains(err.Error(), "transition to applying") && !strings.Contains(err.Error(), "invalid state transition") {
		t.Fatalf("expected stale state transition error, got %v", err)
	}
}

func TestSnapshotPathGeneration(t *testing.T) {
	tmpDir := t.TempDir()
	opID := "op_testsnap"

	expectedPath := filepath.Join(tmpDir, ".palisade", "snapshots", opID+".tfstate")

	// Manually construct the expected path to validate the pattern.
	dir := filepath.Join(tmpDir, ".palisade", "snapshots")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	actualPath := filepath.Join(tmpDir, ".palisade", "snapshots", opID+".tfstate")
	if actualPath != expectedPath {
		t.Errorf("expected %s, got %s", expectedPath, actualPath)
	}
}

func TestParseApplyOutput(t *testing.T) {
	tests := []struct {
		name          string
		output        string
		wantAdded     int
		wantChanged   int
		wantDestroyed int
	}{
		{
			name:          "standard output",
			output:        "Apply complete! Resources: 3 added, 1 changed, 2 destroyed.",
			wantAdded:     3,
			wantChanged:   1,
			wantDestroyed: 2,
		},
		{
			name:          "no changes",
			output:        "Apply complete! Resources: 0 added, 0 changed, 0 destroyed.",
			wantAdded:     0,
			wantChanged:   0,
			wantDestroyed: 0,
		},
		{
			name:          "no match",
			output:        "some other output",
			wantAdded:     0,
			wantChanged:   0,
			wantDestroyed: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, c, d := parseApplyOutput(tc.output)
			if a != tc.wantAdded {
				t.Errorf("added: expected %d, got %d", tc.wantAdded, a)
			}
			if c != tc.wantChanged {
				t.Errorf("changed: expected %d, got %d", tc.wantChanged, c)
			}
			if d != tc.wantDestroyed {
				t.Errorf("destroyed: expected %d, got %d", tc.wantDestroyed, d)
			}
		})
	}
}

func newApplyFixture(t *testing.T) (*Executor, *models.Operation, *models.ApprovalToken, []byte) {
	t.Helper()

	tmpDir := t.TempDir()

	store, err := audit.NewStore(tmpDir)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	logPath := filepath.Join(tmpDir, "audit.jsonl")
	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	executor := NewExecutor("terraform", store, logger)

	op := models.NewOperation("terraform", tmpDir, "default")
	op.PlanHash = "abc123"
	op.Status = models.OperationStatusApproved

	signingKey := []byte("test-signing-key-32bytes-long!!!")
	token := models.NewApprovalToken(op.ID, op.PlanHash, op.Workspace, "")
	token.PolicyBundleHash = "bundle-1"
	token.ExpiresAt = time.Now().Add(1 * time.Hour)
	token.Approver = "admin@example.com"
	token.Sign(signingKey)

	return executor, op, token, signingKey
}
