package analyze

import (
	"math"

	"github.com/palisade-dev/palisade/pkg/models"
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

func ComputeBlastRadius(plan *TerraformPlan, weights map[string]float64) *models.BlastRadiusReport {
	report := &models.BlastRadiusReport{}
	if plan == nil || len(plan.ResourceChanges) == 0 {
		report.Level = models.RiskLevelLow
		return report
	}

	// Count resources by type for dependency bonus
	typeCounts := make(map[string]int)
	for _, rc := range plan.ResourceChanges {
		typeCounts[rc.Type]++
	}

	var totalScore float64
	for _, rc := range plan.ResourceChanges {
		action := primaryAction(rc.Change.Actions)

		switch action {
		case "create":
			report.Creates++
		case "update":
			report.Updates++
		case "delete":
			report.Deletes++
		case "replace":
			report.Replaces++
		}

		aw := actionWeights[action]
		if aw == 0 {
			continue
		}

		report.TotalResources++

		rw := weights[rc.Type]
		if rw == 0 {
			rw = 1.0
		}

		dependencyBonus := 0.1 * float64(typeCounts[rc.Type]-1)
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

func primaryAction(actions []string) string {
	if len(actions) == 0 {
		return "no-op"
	}
	if len(actions) == 2 && contains(actions, "delete") && contains(actions, "create") {
		return "replace"
	}
	return actions[0]
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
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
