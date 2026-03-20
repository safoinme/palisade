package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type EventType string

const (
	EventTypePlanRequested      EventType = "plan_requested"
	EventTypePlanCompleted      EventType = "plan_completed"
	EventTypeAnalysisCompleted  EventType = "analysis_completed"
	EventTypePolicyEvaluated    EventType = "policy_evaluated"
	EventTypeDecisionMade       EventType = "decision_made"
	EventTypeApprovalGranted    EventType = "approval_granted"
	EventTypeApplyRequested     EventType = "apply_requested"
	EventTypeApplyCompleted     EventType = "apply_completed"
)

type AgentInfo struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	PID     int    `json:"pid,omitempty"`
}

type TerraformInfo struct {
	Tool      string `json:"tool,omitempty"`
	Dir       string `json:"dir,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	PlanHash  string `json:"plan_hash,omitempty"`
}

type AnalysisInfo struct {
	BlastRadius *BlastRadiusReport `json:"blast_radius,omitempty"`
}

type PolicyInfo struct {
	Results []PolicyReport `json:"results,omitempty"`
}

type DecisionInfo struct {
	Decision string `json:"decision,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type ApprovalInfo struct {
	TokenID  string `json:"token_id,omitempty"`
	Approver string `json:"approver,omitempty"`
}

type OutcomeInfo struct {
	Status    string `json:"status,omitempty"`
	Added     int    `json:"added,omitempty"`
	Changed   int    `json:"changed,omitempty"`
	Destroyed int    `json:"destroyed,omitempty"`
}

type AuditEntry struct {
	EntryID     string        `json:"entry_id"`
	Timestamp   time.Time     `json:"timestamp"`
	PrevHash    string        `json:"prev_hash"`
	EventType   EventType     `json:"event_type"`
	OperationID string        `json:"operation_id"`
	Agent       *AgentInfo    `json:"agent,omitempty"`
	Terraform   *TerraformInfo `json:"terraform,omitempty"`
	Analysis    *AnalysisInfo  `json:"analysis,omitempty"`
	Policy      *PolicyInfo    `json:"policy,omitempty"`
	Decision    *DecisionInfo  `json:"decision,omitempty"`
	Approval    *ApprovalInfo  `json:"approval,omitempty"`
	Outcome     *OutcomeInfo   `json:"outcome,omitempty"`
	EntryHash   string        `json:"entry_hash"`
}

func NewAuditEntry(eventType EventType, operationID, prevHash string) *AuditEntry {
	return &AuditEntry{
		EntryID:     generateID("aud_"),
		Timestamp:   time.Now().UTC(),
		PrevHash:    prevHash,
		EventType:   eventType,
		OperationID: operationID,
	}
}

func (e *AuditEntry) ComputeHash() string {
	payload := fmt.Sprintf("%s|%d|%s|%s|%s",
		e.EntryID,
		e.Timestamp.Unix(),
		e.PrevHash,
		e.EventType,
		e.OperationID,
	)
	hash := sha256.Sum256([]byte(payload))
	e.EntryHash = hex.EncodeToString(hash[:])
	return e.EntryHash
}
