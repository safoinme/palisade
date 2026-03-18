package models

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type ApprovalToken struct {
	TokenID              string    `json:"token_id"`
	OperationID          string    `json:"operation_id"`
	PlanHash             string    `json:"plan_hash"`
	Workspace            string    `json:"workspace"`
	Environment          string    `json:"environment"`
	PolicyBundleHash     string    `json:"policy_bundle_hash"`
	PolicyResultsSummary string    `json:"policy_results_summary"`
	BlastRadiusScore     float64   `json:"blast_radius_score"`
	Approver             string    `json:"approver"`
	ApprovedAt           time.Time `json:"approved_at"`
	ExpiresAt            time.Time `json:"expires_at"`
	PalisadeVersion      string    `json:"palisade_version"`
	Signature            string    `json:"signature"`
}

func NewApprovalToken(operationID, planHash, workspace, environment string) *ApprovalToken {
	return &ApprovalToken{
		TokenID:     generateID("apt_"),
		OperationID: operationID,
		PlanHash:    planHash,
		Workspace:   workspace,
		Environment: environment,
		ApprovedAt:  time.Now().UTC(),
	}
}

func (t *ApprovalToken) signingPayload() string {
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%f|%s|%d|%d|%s",
		t.TokenID,
		t.OperationID,
		t.PlanHash,
		t.Workspace,
		t.Environment,
		t.PolicyBundleHash,
		t.PolicyResultsSummary,
		t.BlastRadiusScore,
		t.Approver,
		t.ApprovedAt.Unix(),
		t.ExpiresAt.Unix(),
		t.PalisadeVersion,
	)
}

func (t *ApprovalToken) Sign(key []byte) {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(t.signingPayload()))
	t.Signature = hex.EncodeToString(mac.Sum(nil))
}

func (t *ApprovalToken) Verify(key []byte) bool {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(t.signingPayload()))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(t.Signature), []byte(expected))
}
