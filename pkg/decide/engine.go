package decide

import (
	"fmt"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/models"
)

type Decision string

const (
	Allow  Decision = "ALLOW"
	Review Decision = "REVIEW"
	Block  Decision = "BLOCK"
)

type DecisionResult struct {
	Decision         Decision `json:"decision"`
	Reasons          []string `json:"reasons"`
	PolicyViolations []string `json:"policy_violations,omitempty"`
	ApprovalRequired bool     `json:"approval_required"`
}

func Evaluate(
	blast *models.BlastRadiusReport,
	policies []models.PolicyReport,
	cfg *config.BlastRadiusConfig,
	workspace string,
	approvalCfg *config.ApprovalConfig,
) *DecisionResult {
	result := &DecisionResult{
		Decision: Allow,
	}

	// Step 1: Check for any "fail" policy results -> BLOCK
	for _, p := range policies {
		if p.Result == models.PolicyResultFail {
			result.Decision = Block
			result.PolicyViolations = append(result.PolicyViolations, p.Name)
			result.Reasons = append(result.Reasons, fmt.Sprintf("policy %q failed", p.Name))
		}
	}
	if result.Decision == Block {
		return result
	}

	// Step 2: Check for any "approval_required" policy results -> at least REVIEW
	for _, p := range policies {
		if p.Result == models.PolicyResultApprovalRequired {
			result.Decision = Review
			result.ApprovalRequired = true
			result.Reasons = append(result.Reasons, fmt.Sprintf("policy %q requires approval", p.Name))
		}
	}

	// Step 3: Apply blast radius thresholds
	score := int(blast.Score)
	if result.Decision != Review {
		if score >= cfg.RequireReviewAbove {
			result.Decision = Review
			result.Reasons = append(result.Reasons, fmt.Sprintf("blast radius score %d exceeds review threshold %d", score, cfg.RequireReviewAbove))
		} else if score < cfg.AutoApproveBelow {
			// Already Allow, add reason
			result.Reasons = append(result.Reasons, fmt.Sprintf("blast radius score %d is below auto-approve threshold %d", score, cfg.AutoApproveBelow))
		}
	}

	// Step 4: Apply workspace overrides
	if approvalCfg != nil {
		// Check if workspace requires review (minimum REVIEW)
		for _, ws := range approvalCfg.RequireForWorkspaces {
			if ws == workspace {
				if result.Decision == Allow {
					result.Decision = Review
					result.ApprovalRequired = true
					result.Reasons = append(result.Reasons, fmt.Sprintf("workspace %q requires approval", workspace))
				}
				break
			}
		}

		// Check if workspace is auto-approved (override to ALLOW, unless BLOCK)
		for _, ws := range approvalCfg.AutoApproveWorkspaces {
			if ws == workspace {
				if result.Decision != Block {
					result.Decision = Allow
					result.ApprovalRequired = false
					result.Reasons = append(result.Reasons, fmt.Sprintf("workspace %q is auto-approved", workspace))
				}
				break
			}
		}
	}

	return result
}
