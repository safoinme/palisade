package models

import (
	"strings"
	"testing"
	"time"
)

func TestNewApprovalToken(t *testing.T) {
	token := NewApprovalToken("op_abc12345", "sha256:abcdef", "production", "prod")

	if !strings.HasPrefix(token.TokenID, "apt_") {
		t.Errorf("expected token ID prefix 'apt_', got %s", token.TokenID)
	}
	if len(token.TokenID) != 12 { // "apt_" + 8 chars
		t.Errorf("expected token ID length 12, got %d (%s)", len(token.TokenID), token.TokenID)
	}
	if token.OperationID != "op_abc12345" {
		t.Errorf("unexpected operation_id: %s", token.OperationID)
	}
	if token.PlanHash != "sha256:abcdef" {
		t.Errorf("unexpected plan_hash: %s", token.PlanHash)
	}
}

func TestApprovalTokenSignVerify(t *testing.T) {
	key := []byte("test-secret-key-for-hmac")

	token := NewApprovalToken("op_test1234", "sha256:abc", "default", "dev")
	token.Approver = "admin@example.com"
	token.ExpiresAt = time.Now().Add(1 * time.Hour).UTC()
	token.PalisadeVersion = "0.1.0"

	token.Sign(key)

	if token.Signature == "" {
		t.Fatal("signature should not be empty after signing")
	}

	if !token.Verify(key) {
		t.Error("token should verify with correct key")
	}
}

func TestApprovalTokenVerifyWrongKey(t *testing.T) {
	key := []byte("correct-key")
	wrongKey := []byte("wrong-key")

	token := NewApprovalToken("op_test1234", "sha256:abc", "default", "dev")
	token.ExpiresAt = time.Now().Add(1 * time.Hour).UTC()
	token.Sign(key)

	if token.Verify(wrongKey) {
		t.Error("token should not verify with wrong key")
	}
}

func TestApprovalTokenTamperDetection(t *testing.T) {
	key := []byte("test-key")

	token := NewApprovalToken("op_test1234", "sha256:abc", "default", "dev")
	token.ExpiresAt = time.Now().Add(1 * time.Hour).UTC()
	token.Sign(key)

	// Tamper with the token
	token.Workspace = "staging"

	if token.Verify(key) {
		t.Error("tampered token should not verify")
	}
}

func TestApprovalTokenIDUniqueness(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		token := NewApprovalToken("op_test", "hash", "ws", "env")
		if ids[token.TokenID] {
			t.Fatalf("duplicate token ID: %s", token.TokenID)
		}
		ids[token.TokenID] = true
	}
}
