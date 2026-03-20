package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/safoinme/palisade/pkg/models"
)

var testSigningKey = []byte("test-signing-key-32bytes-long!!!")

func testOperation() *models.Operation {
	op := models.NewOperation("terraform", "/tmp/terraform", "production")
	op.PlanHash = "abc123def456"
	op.BlastRadius = &models.BlastRadiusReport{
		Score: 42.5,
		Level: models.RiskLevelMedium,
	}
	return op
}

// --- Token Tests ---

func TestGenerateAndVerifyToken(t *testing.T) {
	op := testOperation()
	token, err := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	if token.OperationID != op.ID {
		t.Errorf("operation_id = %q, want %q", token.OperationID, op.ID)
	}
	if token.PlanHash != op.PlanHash {
		t.Errorf("plan_hash = %q, want %q", token.PlanHash, op.PlanHash)
	}
	if token.Workspace != op.Workspace {
		t.Errorf("workspace = %q, want %q", token.Workspace, op.Workspace)
	}
	if token.Approver != "admin@example.com" {
		t.Errorf("approver = %q, want %q", token.Approver, "admin@example.com")
	}
	if token.BlastRadiusScore != 42.5 {
		t.Errorf("blast_radius_score = %f, want 42.5", token.BlastRadiusScore)
	}
	if token.Signature == "" {
		t.Error("signature should not be empty")
	}

	err = VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != nil {
		t.Fatalf("VerifyToken round-trip failed: %v", err)
	}
}

func TestVerifyTokenExpired(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", -1*time.Second, testSigningKey)

	err := VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestVerifyTokenPlanHashMismatch(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	op.PlanHash = "different-hash"
	err := VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != ErrPlanHashMismatch {
		t.Errorf("expected ErrPlanHashMismatch, got %v", err)
	}
}

func TestVerifyTokenWorkspaceMismatch(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	op.Workspace = "staging"
	err := VerifyToken(token, op, token.PolicyBundleHash, testSigningKey)
	if err != ErrWorkspaceMismatch {
		t.Errorf("expected ErrWorkspaceMismatch, got %v", err)
	}
}

func TestVerifyTokenPolicyBundleMismatch(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	err := VerifyToken(token, op, "different-policy-hash", testSigningKey)
	if err != ErrPolicyBundleMismatch {
		t.Errorf("expected ErrPolicyBundleMismatch, got %v", err)
	}
}

func TestVerifyTokenInvalidSignature(t *testing.T) {
	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	wrongKey := []byte("wrong-signing-key-32bytes-long!!")
	err := VerifyToken(token, op, token.PolicyBundleHash, wrongKey)
	if err != ErrInvalidSignature {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

// --- Logger Tests ---

func TestLoggerWriteAndRead(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	entry1 := &models.AuditEntry{
		EventType:   models.EventTypePlanRequested,
		OperationID: "op_test1",
	}
	entry2 := &models.AuditEntry{
		EventType:   models.EventTypePlanCompleted,
		OperationID: "op_test1",
	}

	if err := logger.Log(entry1); err != nil {
		t.Fatalf("Log entry1: %v", err)
	}
	if err := logger.Log(entry2); err != nil {
		t.Fatalf("Log entry2: %v", err)
	}

	entries, err := logger.Read(time.Time{}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].EventType != models.EventTypePlanRequested {
		t.Errorf("entry[0].EventType = %q, want %q", entries[0].EventType, models.EventTypePlanRequested)
	}
	if entries[1].PrevHash != entries[0].EntryHash {
		t.Errorf("entry[1].PrevHash = %q, want %q (entry[0].EntryHash)", entries[1].PrevHash, entries[0].EntryHash)
	}
}

func TestLoggerReadFilters(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for _, et := range []models.EventType{models.EventTypePlanRequested, models.EventTypePlanCompleted, models.EventTypeApplyRequested} {
		entry := &models.AuditEntry{
			EventType:   et,
			OperationID: "op_test1",
		}
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	entries, err := logger.Read(time.Time{}, []string{string(models.EventTypePlanRequested)})
	if err != nil {
		t.Fatalf("Read with filter: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 filtered entry, got %d", len(entries))
	}
	if entries[0].EventType != models.EventTypePlanRequested {
		t.Errorf("filtered EventType = %q, want %q", entries[0].EventType, models.EventTypePlanRequested)
	}
}

func TestLoggerVerifyValid(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for i := 0; i < 5; i++ {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanRequested,
			OperationID: "op_test1",
		}
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	if err := logger.Verify(); err != nil {
		t.Fatalf("Verify valid chain: %v", err)
	}
}

func TestLoggerVerifyTampered(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for i := 0; i < 3; i++ {
		entry := &models.AuditEntry{
			EventType:   models.EventTypePlanRequested,
			OperationID: "op_test1",
		}
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	// Tamper with the second line
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	// Find second line and modify its operation_id
	var lines [][]byte
	start := 0
	for i, b := range data {
		if b == '\n' {
			lines = append(lines, data[start:i])
			start = i + 1
		}
	}

	var entry models.AuditEntry
	if err := json.Unmarshal(lines[1], &entry); err != nil {
		t.Fatalf("Unmarshal line 2: %v", err)
	}
	entry.OperationID = "op_tampered"
	tampered, _ := json.Marshal(entry)
	lines[1] = tampered

	var out []byte
	for _, line := range lines {
		out = append(out, line...)
		out = append(out, '\n')
	}
	if err := os.WriteFile(logPath, out, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := logger.Verify(); err == nil {
		t.Error("expected Verify to fail on tampered log")
	}
}

func TestLoggerResumesFromExistingFile(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger1, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	entry := &models.AuditEntry{
		EventType:   models.EventTypePlanRequested,
		OperationID: "op_test1",
	}
	if err := logger1.Log(entry); err != nil {
		t.Fatalf("Log: %v", err)
	}

	// Reopen
	logger2, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger reopen: %v", err)
	}
	entry2 := &models.AuditEntry{
		EventType:   models.EventTypePlanCompleted,
		OperationID: "op_test1",
	}
	if err := logger2.Log(entry2); err != nil {
		t.Fatalf("Log after reopen: %v", err)
	}

	if err := logger2.Verify(); err != nil {
		t.Fatalf("Verify after reopen: %v", err)
	}
}

func TestLoggerConcurrentSafety(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry := &models.AuditEntry{
				EventType:   models.EventTypePlanRequested,
				OperationID: "op_concurrent",
			}
			if err := logger.Log(entry); err != nil {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent Log error: %v", err)
	}

	entries, err := logger.Read(time.Time{}, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(entries) != 20 {
		t.Errorf("expected 20 entries, got %d", len(entries))
	}

	if err := logger.Verify(); err != nil {
		t.Errorf("Verify concurrent chain: %v", err)
	}
}

// --- Store Tests ---

func TestStoreOperationCRUD(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	op := testOperation()

	if err := store.SaveOperation(op); err != nil {
		t.Fatalf("SaveOperation: %v", err)
	}

	loaded, err := store.LoadOperation(op.ID)
	if err != nil {
		t.Fatalf("LoadOperation: %v", err)
	}

	if loaded.ID != op.ID {
		t.Errorf("ID = %q, want %q", loaded.ID, op.ID)
	}
	if loaded.Workspace != op.Workspace {
		t.Errorf("Workspace = %q, want %q", loaded.Workspace, op.Workspace)
	}
	if loaded.PlanHash != op.PlanHash {
		t.Errorf("PlanHash = %q, want %q", loaded.PlanHash, op.PlanHash)
	}
}

func TestStorePlanJSON(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	opID := "op_plantest"
	planData := []byte(`{"format_version":"1.0","planned_values":{}}`)

	if err := store.SavePlanJSON(opID, planData); err != nil {
		t.Fatalf("SavePlanJSON: %v", err)
	}

	loaded, err := store.LoadPlanJSON(opID)
	if err != nil {
		t.Fatalf("LoadPlanJSON: %v", err)
	}

	if string(loaded) != string(planData) {
		t.Errorf("plan data mismatch: got %q", string(loaded))
	}
}

func TestStoreApproval(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	op := testOperation()
	token, _ := GenerateToken(op, "admin@example.com", 1*time.Hour, testSigningKey)

	if err := store.SaveApproval(op.ID, token); err != nil {
		t.Fatalf("SaveApproval: %v", err)
	}

	loaded, err := store.LoadApproval(op.ID)
	if err != nil {
		t.Fatalf("LoadApproval: %v", err)
	}

	if loaded.TokenID != token.TokenID {
		t.Errorf("TokenID = %q, want %q", loaded.TokenID, token.TokenID)
	}
	if loaded.Approver != token.Approver {
		t.Errorf("Approver = %q, want %q", loaded.Approver, token.Approver)
	}
}

func TestStoreOutcome(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	opID := "op_outcometest"
	outcome := &models.ApplyOutcome{
		Status:    models.ApplyStatusSuccess,
		Added:     3,
		Changed:   1,
		Destroyed: 0,
	}

	if err := store.SaveOutcome(opID, outcome); err != nil {
		t.Fatalf("SaveOutcome: %v", err)
	}

	// Verify file exists
	path := filepath.Join(dir, ".palisade", "operations", opID, "outcome.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("outcome file not found: %v", err)
	}

	var loaded models.ApplyOutcome
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshal outcome: %v", err)
	}
	if loaded.Added != 3 {
		t.Errorf("Added = %d, want 3", loaded.Added)
	}
}

func TestStoreStateSnapshot(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	opID := "op_snapshot"
	stateData := []byte(`{"version":4,"serial":1}`)

	if err := store.SaveStateSnapshot(opID, stateData); err != nil {
		t.Fatalf("SaveStateSnapshot: %v", err)
	}

	path := filepath.Join(dir, ".palisade", "snapshots", opID+".tfstate")
	loaded, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("snapshot file not found: %v", err)
	}
	if string(loaded) != string(stateData) {
		t.Errorf("state data mismatch")
	}
}

func TestStoreLoadNonExistent(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	_, err = store.LoadOperation("op_nonexistent")
	if err == nil {
		t.Error("expected error loading non-existent operation")
	}

	_, err = store.LoadPlanJSON("op_nonexistent")
	if err == nil {
		t.Error("expected error loading non-existent plan")
	}

	_, err = store.LoadApproval("op_nonexistent")
	if err == nil {
		t.Error("expected error loading non-existent approval")
	}
}
