package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/palisade-dev/palisade/pkg/models"
)

// Store persists operations, plans, approvals, and outcomes to disk.
type Store struct {
	baseDir string
}

// NewStore creates a Store rooted at baseDir, creating the operations directory if needed.
func NewStore(baseDir string) (*Store, error) {
	opsDir := filepath.Join(baseDir, ".palisade", "operations")
	if err := os.MkdirAll(opsDir, 0755); err != nil {
		return nil, fmt.Errorf("create operations dir: %w", err)
	}
	snapshotDir := filepath.Join(baseDir, ".palisade", "snapshots")
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		return nil, fmt.Errorf("create snapshots dir: %w", err)
	}
	return &Store{baseDir: baseDir}, nil
}

func (s *Store) opDir(opID string) string {
	return filepath.Join(s.baseDir, ".palisade", "operations", opID)
}

func (s *Store) ensureOpDir(opID string) error {
	return os.MkdirAll(s.opDir(opID), 0755)
}

func (s *Store) writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (s *Store) readJSON(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// SaveOperation persists an operation to disk.
func (s *Store) SaveOperation(op *models.Operation) error {
	if err := s.ensureOpDir(op.ID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(op.ID), "operation.json")
	return s.writeJSON(path, op)
}

// LoadOperation reads an operation from disk.
func (s *Store) LoadOperation(opID string) (*models.Operation, error) {
	path := filepath.Join(s.opDir(opID), "operation.json")
	var op models.Operation
	if err := s.readJSON(path, &op); err != nil {
		return nil, fmt.Errorf("load operation %s: %w", opID, err)
	}
	return &op, nil
}

// SavePlanJSON persists the Terraform plan JSON output.
func (s *Store) SavePlanJSON(opID string, data []byte) error {
	if err := s.ensureOpDir(opID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(opID), "plan.json")
	return os.WriteFile(path, data, 0644)
}

// LoadPlanJSON reads the Terraform plan JSON output.
func (s *Store) LoadPlanJSON(opID string) ([]byte, error) {
	path := filepath.Join(s.opDir(opID), "plan.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load plan %s: %w", opID, err)
	}
	return data, nil
}

// SaveApproval persists an approval token for an operation.
func (s *Store) SaveApproval(opID string, token *models.ApprovalToken) error {
	if err := s.ensureOpDir(opID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(opID), "approval.json")
	return s.writeJSON(path, token)
}

// LoadApproval reads an approval token for an operation.
func (s *Store) LoadApproval(opID string) (*models.ApprovalToken, error) {
	path := filepath.Join(s.opDir(opID), "approval.json")
	var token models.ApprovalToken
	if err := s.readJSON(path, &token); err != nil {
		return nil, fmt.Errorf("load approval %s: %w", opID, err)
	}
	return &token, nil
}

// SaveOutcome persists an apply outcome for an operation.
func (s *Store) SaveOutcome(opID string, outcome *models.ApplyOutcome) error {
	if err := s.ensureOpDir(opID); err != nil {
		return fmt.Errorf("ensure op dir: %w", err)
	}
	path := filepath.Join(s.opDir(opID), "outcome.json")
	return s.writeJSON(path, outcome)
}

// SaveStateSnapshot persists a Terraform state snapshot.
func (s *Store) SaveStateSnapshot(opID string, stateData []byte) error {
	path := filepath.Join(s.baseDir, ".palisade", "snapshots", opID+".tfstate")
	return os.WriteFile(path, stateData, 0644)
}
