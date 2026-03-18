package models

import (
	"strings"
	"testing"
)

func TestNewAuditEntry(t *testing.T) {
	entry := NewAuditEntry(EventTypePlanRequested, "op_test1234", "")

	if !strings.HasPrefix(entry.EntryID, "aud_") {
		t.Errorf("expected entry ID prefix 'aud_', got %s", entry.EntryID)
	}
	if entry.EventType != EventTypePlanRequested {
		t.Errorf("expected event type plan_requested, got %s", entry.EventType)
	}
	if entry.OperationID != "op_test1234" {
		t.Errorf("unexpected operation_id: %s", entry.OperationID)
	}
	if entry.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}

func TestAuditEntryComputeHash(t *testing.T) {
	entry := NewAuditEntry(EventTypePlanRequested, "op_test1234", "")
	hash := entry.ComputeHash()

	if hash == "" {
		t.Fatal("hash should not be empty")
	}
	if entry.EntryHash != hash {
		t.Error("entry_hash field should match returned hash")
	}
	if len(hash) != 64 { // SHA-256 hex
		t.Errorf("expected hash length 64, got %d", len(hash))
	}
}

func TestAuditEntryHashDeterministic(t *testing.T) {
	entry := NewAuditEntry(EventTypePlanCompleted, "op_test1234", "prev_hash_abc")
	hash1 := entry.ComputeHash()
	hash2 := entry.ComputeHash()

	if hash1 != hash2 {
		t.Error("hash computation should be deterministic")
	}
}

func TestAuditEntryHashChain(t *testing.T) {
	entry1 := NewAuditEntry(EventTypePlanRequested, "op_test1234", "")
	hash1 := entry1.ComputeHash()

	entry2 := NewAuditEntry(EventTypePlanCompleted, "op_test1234", hash1)
	hash2 := entry2.ComputeHash()

	entry3 := NewAuditEntry(EventTypeAnalysisCompleted, "op_test1234", hash2)
	hash3 := entry3.ComputeHash()

	// Each hash should be unique
	if hash1 == hash2 || hash2 == hash3 || hash1 == hash3 {
		t.Error("chain entries should have unique hashes")
	}

	// Verify chain integrity
	if entry2.PrevHash != hash1 {
		t.Error("entry2 prev_hash should equal entry1 hash")
	}
	if entry3.PrevHash != hash2 {
		t.Error("entry3 prev_hash should equal entry2 hash")
	}
}

func TestAuditEntryDifferentInputsDifferentHash(t *testing.T) {
	e1 := NewAuditEntry(EventTypePlanRequested, "op_aaaaaaaa", "")
	e2 := NewAuditEntry(EventTypePlanCompleted, "op_aaaaaaaa", "")

	// Force same timestamps for deterministic comparison
	e2.Timestamp = e1.Timestamp
	e2.EntryID = e1.EntryID

	h1 := e1.ComputeHash()
	h2 := e2.ComputeHash()

	if h1 == h2 {
		t.Error("different event types should produce different hashes")
	}
}
