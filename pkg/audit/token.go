package audit

import (
	"errors"
	"time"

	"github.com/palisade-dev/palisade/pkg/models"
)

var (
	ErrPlanHashMismatch       = errors.New("token plan hash does not match operation")
	ErrTokenExpired           = errors.New("approval token has expired")
	ErrPolicyBundleMismatch   = errors.New("token policy bundle hash does not match current")
	ErrWorkspaceMismatch      = errors.New("token workspace does not match operation")
	ErrInvalidSignature       = errors.New("token HMAC signature is invalid")
)

// GenerateToken creates a signed approval token bound to the given operation.
func GenerateToken(op *models.Operation, approver string, ttl time.Duration, signingKey []byte) (*models.ApprovalToken, error) {
	token := models.NewApprovalToken(op.ID, op.PlanHash, op.Workspace, "")
	token.Approver = approver
	token.ExpiresAt = token.ApprovedAt.Add(ttl)
	if op.BlastRadius != nil {
		token.BlastRadiusScore = op.BlastRadius.Score
	}
	token.PalisadeVersion = "0.1.0"
	token.Sign(signingKey)
	return token, nil
}

// VerifyToken checks all bindings between the token, operation, and current policy state.
func VerifyToken(token *models.ApprovalToken, op *models.Operation, policyBundleHash string, signingKey []byte) error {
	if token.PlanHash != op.PlanHash {
		return ErrPlanHashMismatch
	}
	if time.Now().After(token.ExpiresAt) {
		return ErrTokenExpired
	}
	if token.PolicyBundleHash != policyBundleHash {
		return ErrPolicyBundleMismatch
	}
	if token.Workspace != op.Workspace {
		return ErrWorkspaceMismatch
	}
	if !token.Verify(signingKey) {
		return ErrInvalidSignature
	}
	return nil
}
