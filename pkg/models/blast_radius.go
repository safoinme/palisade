package models

type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "LOW"
	RiskLevelMedium RiskLevel = "MEDIUM"
	RiskLevelHigh   RiskLevel = "HIGH"
)

type ResourceRisk struct {
	Address   string   `json:"address"`
	Action    string   `json:"action"`
	RiskScore float64  `json:"risk_score"`
	Flags     []string `json:"flags,omitempty"`
}

type BlastRadiusReport struct {
	Score          float64        `json:"score"`
	Level          RiskLevel      `json:"level"`
	TotalResources int            `json:"total_resources"`
	Creates        int            `json:"creates"`
	Updates        int            `json:"updates"`
	Deletes        int            `json:"deletes"`
	Replaces       int            `json:"replaces"`
	Resources      []ResourceRisk `json:"resources,omitempty"`
}
