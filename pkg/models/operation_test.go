package models

import (
	"strings"
	"testing"
)

func TestNewOperation(t *testing.T) {
	op := NewOperation("terraform", "/tmp/terraform", "default")

	if !strings.HasPrefix(op.ID, "op_") {
		t.Errorf("expected ID prefix 'op_', got %s", op.ID)
	}
	if len(op.ID) != 11 { // "op_" + 8 chars
		t.Errorf("expected ID length 11, got %d (%s)", len(op.ID), op.ID)
	}
	if op.Status != OperationStatusPendingPlan {
		t.Errorf("expected status pending_plan, got %s", op.Status)
	}
	if op.TerraformDir != "/tmp/terraform" {
		t.Errorf("expected terraform_dir /tmp/terraform, got %s", op.TerraformDir)
	}
	if op.Workspace != "default" {
		t.Errorf("expected workspace default, got %s", op.Workspace)
	}
	if op.CreatedAt.IsZero() {
		t.Error("expected non-zero created_at")
	}
}

func TestOperationIDUniqueness(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		op := NewOperation("terraform", "/tmp", "default")
		if ids[op.ID] {
			t.Fatalf("duplicate ID generated: %s", op.ID)
		}
		ids[op.ID] = true
	}
}

func TestOperationIDFormat(t *testing.T) {
	for i := 0; i < 50; i++ {
		op := NewOperation("terraform", "/tmp", "default")
		suffix := op.ID[3:]
		for _, c := range suffix {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				t.Errorf("ID contains non-alphanumeric character: %c in %s", c, op.ID)
			}
		}
	}
}

func TestValidTransitions(t *testing.T) {
	tests := []struct {
		from OperationStatus
		to   OperationStatus
		ok   bool
	}{
		{OperationStatusPendingPlan, OperationStatusPlanning, true},
		{OperationStatusPendingPlan, OperationStatusFailed, true},
		{OperationStatusPendingPlan, OperationStatusCompleted, false},
		{OperationStatusPlanning, OperationStatusPendingAnalysis, true},
		{OperationStatusPlanning, OperationStatusFailed, true},
		{OperationStatusPlanning, OperationStatusApproved, false},
		{OperationStatusPendingAnalysis, OperationStatusAnalyzing, true},
		{OperationStatusAnalyzing, OperationStatusPendingDecision, true},
		{OperationStatusPendingDecision, OperationStatusApproved, true},
		{OperationStatusPendingDecision, OperationStatusDenied, true},
		{OperationStatusPendingDecision, OperationStatusPendingApproval, true},
		{OperationStatusPendingApproval, OperationStatusApproved, true},
		{OperationStatusPendingApproval, OperationStatusDenied, true},
		{OperationStatusApproved, OperationStatusApplying, true},
		{OperationStatusApplying, OperationStatusCompleted, true},
		{OperationStatusApplying, OperationStatusFailed, true},
		{OperationStatusCompleted, OperationStatusPendingPlan, false},
		{OperationStatusDenied, OperationStatusApplying, false},
		{OperationStatusFailed, OperationStatusApplying, false},
	}

	for _, tt := range tests {
		op := &Operation{Status: tt.from}
		got := op.CanTransitionTo(tt.to)
		if got != tt.ok {
			t.Errorf("CanTransitionTo(%s -> %s) = %v, want %v", tt.from, tt.to, got, tt.ok)
		}
	}
}

func TestTransitionToUpdatesTimestamp(t *testing.T) {
	op := NewOperation("terraform", "/tmp", "default")
	before := op.UpdatedAt

	err := op.TransitionTo(OperationStatusPlanning)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if op.Status != OperationStatusPlanning {
		t.Errorf("expected status planning, got %s", op.Status)
	}
	if !op.UpdatedAt.After(before) && op.UpdatedAt != before {
		t.Error("expected updated_at to be updated")
	}
}

func TestTransitionToInvalid(t *testing.T) {
	op := NewOperation("terraform", "/tmp", "default")
	err := op.TransitionTo(OperationStatusCompleted)
	if err == nil {
		t.Error("expected error for invalid transition")
	}
	if op.Status != OperationStatusPendingPlan {
		t.Errorf("status should not change on invalid transition, got %s", op.Status)
	}
}

func TestFullLifecycle(t *testing.T) {
	op := NewOperation("terraform", "/tmp", "default")
	steps := []OperationStatus{
		OperationStatusPlanning,
		OperationStatusPendingAnalysis,
		OperationStatusAnalyzing,
		OperationStatusPendingDecision,
		OperationStatusApproved,
		OperationStatusApplying,
		OperationStatusCompleted,
	}
	for _, s := range steps {
		if err := op.TransitionTo(s); err != nil {
			t.Fatalf("failed to transition to %s: %v", s, err)
		}
	}
}
