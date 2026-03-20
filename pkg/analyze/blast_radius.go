package analyze

import (
	"math"

	"github.com/safoinme/palisade/pkg/models"
	"github.com/safoinme/palisade/pkg/tool"
)

var actionWeights = map[string]float64{
	"delete":  5.0,
	"replace": 4.0,
	"update":  2.0,
	"create":  1.0,
	"read":    0.0,
	"no-op":   0.0,
}

const normalizationFactor = 10.0

// ComputeBlastRadius computes the blast radius from a TerraformPlan.
// It internally converts to a NormalizedPlan and delegates to ComputeBlastRadiusFromNormalized.
func ComputeBlastRadius(plan *TerraformPlan, weights map[string]float64) *models.BlastRadiusReport {
	if plan == nil {
		return &models.BlastRadiusReport{Level: models.RiskLevelLow}
	}

	normalized := terraformPlanToNormalized(plan)
	return ComputeBlastRadiusFromNormalized(normalized, weights)
}

// ComputeBlastRadiusFromNormalized computes the blast radius from a tool-agnostic NormalizedPlan.
func ComputeBlastRadiusFromNormalized(plan *tool.NormalizedPlan, weights map[string]float64) *models.BlastRadiusReport {
	report := &models.BlastRadiusReport{}
	if plan == nil || len(plan.ResourceChanges) == 0 {
		report.Level = models.RiskLevelLow
		return report
	}

	// Count resources by type for dependency bonus
	typeCounts := make(map[string]int)
	for _, rc := range plan.ResourceChanges {
		typeCounts[rc.ResourceType]++
	}

	var totalScore float64
	for _, rc := range plan.ResourceChanges {
		action := string(rc.Action)

		switch rc.Action {
		case tool.ActionCreate:
			report.Creates++
		case tool.ActionUpdate:
			report.Updates++
		case tool.ActionDelete:
			report.Deletes++
		case tool.ActionReplace:
			report.Replaces++
		}

		aw := actionWeights[action]
		if aw == 0 {
			continue
		}

		report.TotalResources++

		rw := weights[rc.ResourceType]
		if rw == 0 {
			rw = 1.0
		}

		dependencyBonus := 0.1 * float64(typeCounts[rc.ResourceType]-1)
		resourceScore := aw * rw * (1 + dependencyBonus)
		totalScore += resourceScore

		report.Resources = append(report.Resources, models.ResourceRisk{
			Address:   rc.Address,
			Action:    action,
			RiskScore: resourceScore,
		})
	}

	report.Score = math.Min(100, totalScore/normalizationFactor)
	report.Level = classifyLevel(report.Score)
	return report
}

// terraformPlanToNormalized converts a TerraformPlan to a NormalizedPlan.
func terraformPlanToNormalized(plan *TerraformPlan) *tool.NormalizedPlan {
	changes := make([]tool.NormalizedChange, 0, len(plan.ResourceChanges))
	for _, rc := range plan.ResourceChanges {
		changes = append(changes, tool.NormalizedChange{
			Address:      rc.Address,
			ResourceType: rc.Type,
			Action:       tool.TerraformPrimaryAction(rc.Change.Actions),
			Provider:     rc.ProviderName,
			Before:       rc.Change.Before,
			After:        rc.Change.After,
		})
	}

	return &tool.NormalizedPlan{
		Tool:            tool.ToolTerraform,
		ResourceChanges: changes,
	}
}


func classifyLevel(score float64) models.RiskLevel {
	switch {
	case score >= 75:
		return models.RiskLevelHigh
	case score >= 25:
		return models.RiskLevelMedium
	default:
		return models.RiskLevelLow
	}
}
