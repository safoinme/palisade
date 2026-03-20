package signing

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveSigningKeyFromEnv(t *testing.T) {
	t.Setenv("PALISADE_SIGNING_KEY", "my-test-key")

	key, err := ResolveSigningKey(t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(key) != "my-test-key" {
		t.Errorf("expected %q, got %q", "my-test-key", string(key))
	}
}

func TestResolveSigningKeyFromFile(t *testing.T) {
	dir := t.TempDir()
	keyDir := filepath.Join(dir, ".palisade")
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keyDir, "signing.key"), []byte("file-key"), 0600); err != nil {
		t.Fatal(err)
	}

	key, err := ResolveSigningKey(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(key) != "file-key" {
		t.Errorf("expected %q, got %q", "file-key", string(key))
	}
}

func TestResolveSigningKeyDerived(t *testing.T) {
	dir := t.TempDir()

	key, err := ResolveSigningKey(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(key) != 32 {
		t.Errorf("expected 32-byte derived key, got %d bytes", len(key))
	}

	// Same dir should produce same key
	key2, _ := ResolveSigningKey(dir)
	if string(key) != string(key2) {
		t.Error("expected same derived key for same directory")
	}
}

func TestGenerateKeyFile(t *testing.T) {
	dir := t.TempDir()

	keyPath, err := GenerateKeyFile(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if keyPath != filepath.Join(dir, ".palisade", "signing.key") {
		t.Errorf("unexpected key path: %s", keyPath)
	}

	// Verify file exists and has correct permissions
	info, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("key file not found: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected mode 0600, got %o", info.Mode().Perm())
	}

	// Verify content is hex-encoded 32 bytes (64 hex chars)
	data, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 64 {
		t.Errorf("expected 64 hex chars, got %d", len(data))
	}
}

func TestResolveSigningKeyPriority(t *testing.T) {
	dir := t.TempDir()

	// Set up file key
	keyDir := filepath.Join(dir, ".palisade")
	os.MkdirAll(keyDir, 0755)
	os.WriteFile(filepath.Join(keyDir, "signing.key"), []byte("file-key"), 0600)

	// Env should take priority
	t.Setenv("PALISADE_SIGNING_KEY", "env-key")

	key, err := ResolveSigningKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	if string(key) != "env-key" {
		t.Errorf("env should take priority, got %q", string(key))
	}
}
