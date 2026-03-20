package models

import (
	"crypto/rand"
	"fmt"
	"time"
)

type OperationStatus string

const (
	OperationStatusPendingPlan      OperationStatus = "pending_plan"
	OperationStatusPlanning         OperationStatus = "planning"
	OperationStatusPendingAnalysis  OperationStatus = "pending_analysis"
	OperationStatusAnalyzing        OperationStatus = "analyzing"
	OperationStatusPendingDecision  OperationStatus = "pending_decision"
	OperationStatusApproved         OperationStatus = "approved"
	OperationStatusDenied           OperationStatus = "denied"
	OperationStatusPendingApproval  OperationStatus = "pending_approval"
	OperationStatusApplying         OperationStatus = "applying"
	OperationStatusCompleted        OperationStatus = "completed"
	OperationStatusFailed           OperationStatus = "failed"
)

var validTransitions = map[OperationStatus][]OperationStatus{
	OperationStatusPendingPlan:     {OperationStatusPlanning, OperationStatusFailed},
	OperationStatusPlanning:        {OperationStatusPendingAnalysis, OperationStatusFailed},
	OperationStatusPendingAnalysis: {OperationStatusAnalyzing, OperationStatusFailed},
	OperationStatusAnalyzing:       {OperationStatusPendingDecision, OperationStatusFailed},
	OperationStatusPendingDecision: {OperationStatusApproved, OperationStatusDenied, OperationStatusPendingApproval, OperationStatusFailed},
	OperationStatusPendingApproval: {OperationStatusApproved, OperationStatusDenied, OperationStatusFailed},
	OperationStatusApproved:        {OperationStatusApplying, OperationStatusFailed},
	OperationStatusApplying:        {OperationStatusCompleted, OperationStatusFailed},
}

type Operation struct {
	ID              string              `json:"id"`
	Status          OperationStatus     `json:"status"`
	Tool            string              `json:"tool"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	TerraformDir    string              `json:"terraform_dir"`
	WorkingDir      string              `json:"working_dir"`
	Workspace       string              `json:"workspace"`
	PlanFile        string              `json:"plan_file,omitempty"`
	PlanHash        string              `json:"plan_hash,omitempty"`
	PlanJSON        string              `json:"plan_json,omitempty"`
	BlastRadius     *BlastRadiusReport  `json:"blast_radius,omitempty"`
	PolicyResults   []PolicyReport      `json:"policy_results,omitempty"`
	Decision        string              `json:"decision,omitempty"`
	ApprovalToken   *ApprovalToken      `json:"approval_token,omitempty"`
	StateSnapshot   string              `json:"state_snapshot,omitempty"`
	Outcome         *ApplyOutcome       `json:"outcome,omitempty"`
}

func generateID(prefix string) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("failed to generate random ID: %v", err))
	}
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return prefix + string(b)
}

func NewOperation(toolName, dir, workspace string) *Operation {
	now := time.Now().UTC()
	if toolName == "" {
		toolName = "terraform"
	}
	return &Operation{
		ID:           generateID("op_"),
		Status:       OperationStatusPendingPlan,
		Tool:         toolName,
		CreatedAt:    now,
		UpdatedAt:    now,
		TerraformDir: dir,
		WorkingDir:   dir,
		Workspace:    workspace,
	}
}

func (o *Operation) CanTransitionTo(target OperationStatus) bool {
	allowed, ok := validTransitions[o.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

func (o *Operation) TransitionTo(target OperationStatus) error {
	if !o.CanTransitionTo(target) {
		return fmt.Errorf("invalid state transition from %s to %s", o.Status, target)
	}
	o.Status = target
	o.UpdatedAt = time.Now().UTC()
	return nil
}
