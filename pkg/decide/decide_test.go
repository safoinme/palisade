package decide

import (
	"testing"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/models"
)

func defaultBlastCfg() *config.BlastRadiusConfig {
	return &config.BlastRadiusConfig{
		AutoApproveBelow:   25,
		RequireReviewAbove: 24,
		BlockAbove:         100,
	}
}

func defaultApprovalCfg() *config.ApprovalConfig {
	return &config.ApprovalConfig{
		RequireForWorkspaces:  []string{"production"},
		AutoApproveWorkspaces: []string{"sandbox"},
	}
}

func blastReport(score float64, level models.RiskLevel) *models.BlastRadiusReport {
	return &models.BlastRadiusReport{
		Score: score,
		Level: level,
	}
}

func passPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceBuiltin, Result: models.PolicyResultPass}
}

func warnPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceBuiltin, Result: models.PolicyResultWarn}
}

func approvalPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceCustom, Result: models.PolicyResultApprovalRequired}
}

func failPolicy(name string) models.PolicyReport {
	return models.PolicyReport{Name: name, Source: models.PolicySourceCustom, Result: models.PolicyResultFail}
}

func TestLowBlastAllPass(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Allow {
		t.Errorf("expected ALLOW, got %s", result.Decision)
	}
	if result.ApprovalRequired {
		t.Error("expected ApprovalRequired=false")
	}
}

func TestLowBlastApprovalPolicy(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{approvalPolicy("sensitive-change")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW, got %s", result.Decision)
	}
	if !result.ApprovalRequired {
		t.Error("expected ApprovalRequired=true")
	}
}

func TestAnyBlastBlockPolicy(t *testing.T) {
	for _, level := range []struct {
		score float64
		level models.RiskLevel
	}{
		{10, models.RiskLevelLow},
		{50, models.RiskLevelMedium},
		{90, models.RiskLevelHigh},
	} {
		result := Evaluate(
			blastReport(level.score, level.level),
			[]models.PolicyReport{failPolicy("no-public-s3")},
			defaultBlastCfg(),
			"dev",
			defaultApprovalCfg(),
		)
		if result.Decision != Block {
			t.Errorf("score=%v: expected BLOCK, got %s", level.score, result.Decision)
		}
		if len(result.PolicyViolations) != 1 || result.PolicyViolations[0] != "no-public-s3" {
			t.Errorf("expected policy violation 'no-public-s3', got %v", result.PolicyViolations)
		}
	}
}

func TestMediumBlastAllPass(t *testing.T) {
	result := Evaluate(
		blastReport(50, models.RiskLevelMedium),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW, got %s", result.Decision)
	}
}

func TestHighBlastAllPass(t *testing.T) {
	result := Evaluate(
		blastReport(90, models.RiskLevelHigh),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW, got %s", result.Decision)
	}
}

func TestProductionWorkspaceOverride(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"production",
		defaultApprovalCfg(),
	)
	if result.Decision != Review {
		t.Errorf("expected REVIEW for production workspace, got %s", result.Decision)
	}
	if !result.ApprovalRequired {
		t.Error("expected ApprovalRequired=true for production workspace")
	}
}

func TestSandboxWorkspaceOverride(t *testing.T) {
	result := Evaluate(
		blastReport(50, models.RiskLevelMedium),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"sandbox",
		defaultApprovalCfg(),
	)
	if result.Decision != Allow {
		t.Errorf("expected ALLOW for sandbox workspace, got %s", result.Decision)
	}
}

func TestBlockPolicySandboxStillBlocks(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{failPolicy("no-public-s3")},
		defaultBlastCfg(),
		"sandbox",
		defaultApprovalCfg(),
	)
	if result.Decision != Block {
		t.Errorf("expected BLOCK even in sandbox, got %s", result.Decision)
	}
}

func TestReasonsPopulated(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{passPolicy("no-delete")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if len(result.Reasons) == 0 {
		t.Error("expected reasons to be populated")
	}
}

func TestLowBlastWarningsAllow(t *testing.T) {
	result := Evaluate(
		blastReport(10, models.RiskLevelLow),
		[]models.PolicyReport{warnPolicy("tag-check")},
		defaultBlastCfg(),
		"dev",
		defaultApprovalCfg(),
	)
	if result.Decision != Allow {
		t.Errorf("expected ALLOW for low blast + warnings, got %s", result.Decision)
	}
}
