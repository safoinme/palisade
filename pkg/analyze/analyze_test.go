package analyze

import (
	"encoding/json"
	"testing"

	"github.com/palisade-dev/palisade/pkg/models"
)

var defaultWeights = map[string]float64{
	"aws_rds_instance":     5.0,
	"aws_vpc":              4.0,
	"aws_iam_role":         3.0,
	"aws_security_group":   3.0,
	"aws_s3_bucket":        2.0,
}

func TestParsePlanJSON(t *testing.T) {
	plan, err := ParsePlanJSON("../../policies/testdata/plan_safe_create/plan.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.FormatVersion != "1.2" {
		t.Errorf("format_version = %q, want %q", plan.FormatVersion, "1.2")
	}
	if plan.TerraformVersion != "1.7.0" {
		t.Errorf("terraform_version = %q, want %q", plan.TerraformVersion, "1.7.0")
	}
	if len(plan.ResourceChanges) != 2 {
		t.Fatalf("resource_changes count = %d, want 2", len(plan.ResourceChanges))
	}
	rc := plan.ResourceChanges[0]
	if rc.Address != "aws_s3_bucket.app_data" {
		t.Errorf("address = %q, want %q", rc.Address, "aws_s3_bucket.app_data")
	}
	if rc.Type != "aws_s3_bucket" {
		t.Errorf("type = %q, want %q", rc.Type, "aws_s3_bucket")
	}
	if len(rc.Change.Actions) != 1 || rc.Change.Actions[0] != "create" {
		t.Errorf("actions = %v, want [create]", rc.Change.Actions)
	}
}

func TestParsePlanJSONBytes(t *testing.T) {
	data := `{"format_version":"1.0","terraform_version":"1.5.0","resource_changes":[]}`
	plan, err := ParsePlanJSONBytes([]byte(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.FormatVersion != "1.0" {
		t.Errorf("format_version = %q, want %q", plan.FormatVersion, "1.0")
	}
	if len(plan.ResourceChanges) != 0 {
		t.Errorf("resource_changes count = %d, want 0", len(plan.ResourceChanges))
	}
}

func TestParsePlanJSON_FileNotFound(t *testing.T) {
	_, err := ParsePlanJSON("/nonexistent/path.json")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestParsePlanJSONBytes_InvalidJSON(t *testing.T) {
	_, err := ParsePlanJSONBytes([]byte("not json"))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestComputeBlastRadius_EmptyPlan(t *testing.T) {
	plan := &TerraformPlan{}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Score != 0 {
		t.Errorf("score = %f, want 0", report.Score)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want %q", report.Level, models.RiskLevelLow)
	}
	if report.TotalResources != 0 {
		t.Errorf("total_resources = %d, want 0", report.TotalResources)
	}
}

func TestComputeBlastRadius_NilPlan(t *testing.T) {
	report := ComputeBlastRadius(nil, defaultWeights)
	if report.Score != 0 {
		t.Errorf("score = %f, want 0", report.Score)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want %q", report.Level, models.RiskLevelLow)
	}
}

func TestComputeBlastRadius_SafeCreate(t *testing.T) {
	plan, err := ParsePlanJSON("../../policies/testdata/plan_safe_create/plan.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Creates != 2 {
		t.Errorf("creates = %d, want 2", report.Creates)
	}
	if report.Deletes != 0 {
		t.Errorf("deletes = %d, want 0", report.Deletes)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want LOW", report.Level)
	}
}

func TestComputeBlastRadius_RiskyDelete(t *testing.T) {
	plan, err := ParsePlanJSON("../../policies/testdata/plan_risky_delete/plan.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Deletes != 1 {
		t.Errorf("deletes = %d, want 1", report.Deletes)
	}
	if report.Creates != 2 {
		t.Errorf("creates = %d, want 2", report.Creates)
	}
	if report.TotalResources != 3 {
		t.Errorf("total_resources = %d, want 3", report.TotalResources)
	}
}

func TestComputeBlastRadius_SingleCreate(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_s3_bucket.test",
				Type:    "aws_s3_bucket",
				Change:  Change{Actions: []string{"create"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// score = min(100, (1.0 * 2.0 * (1+0)) / 10) = 0.2
	if report.Score != 0.2 {
		t.Errorf("score = %f, want 0.2", report.Score)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want LOW", report.Level)
	}
	if report.Creates != 1 {
		t.Errorf("creates = %d, want 1", report.Creates)
	}
}

func TestComputeBlastRadius_AllDeletes(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{Address: "aws_rds_instance.a", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_rds_instance.b", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_vpc.main", Type: "aws_vpc", Change: Change{Actions: []string{"delete"}}},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// rds_a: 5.0 * 5.0 * (1 + 0.1) = 27.5
	// rds_b: 5.0 * 5.0 * (1 + 0.1) = 27.5
	// vpc:   5.0 * 4.0 * (1 + 0.0) = 20.0
	// total = 75.0 / 10 = 7.5 → wait, that's not right
	// Actually: dependency bonus = 0.1 * (count - 1)
	// rds count = 2, vpc count = 1
	// rds_a: 5.0 * 5.0 * (1 + 0.1*1) = 27.5
	// rds_b: 5.0 * 5.0 * (1 + 0.1*1) = 27.5
	// vpc:   5.0 * 4.0 * (1 + 0.0)   = 20.0
	// total = 75.0 / 10 = 7.5
	expected := 7.5
	if report.Score != expected {
		t.Errorf("score = %f, want %f", report.Score, expected)
	}
	if report.Deletes != 3 {
		t.Errorf("deletes = %d, want 3", report.Deletes)
	}
}

func TestComputeBlastRadius_Replace(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_rds_instance.main",
				Type:    "aws_rds_instance",
				Change:  Change{Actions: []string{"delete", "create"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// replace: 4.0 * 5.0 * (1 + 0) / 10 = 2.0
	if report.Score != 2.0 {
		t.Errorf("score = %f, want 2.0", report.Score)
	}
	if report.Replaces != 1 {
		t.Errorf("replaces = %d, want 1", report.Replaces)
	}
}

func TestComputeBlastRadius_DefaultWeight(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_instance.web",
				Type:    "aws_instance",
				Change:  Change{Actions: []string{"create"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	// create=1.0, default weight=1.0, no dep bonus
	// score = 1.0 * 1.0 * 1.0 / 10 = 0.1
	if report.Score != 0.1 {
		t.Errorf("score = %f, want 0.1", report.Score)
	}
}

func TestComputeBlastRadius_ReadNoOp(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{Address: "data.aws_ami.latest", Type: "aws_ami", Change: Change{Actions: []string{"read"}}},
			{Address: "aws_s3_bucket.keep", Type: "aws_s3_bucket", Change: Change{Actions: []string{"no-op"}}},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Score != 0 {
		t.Errorf("score = %f, want 0", report.Score)
	}
	if report.TotalResources != 0 {
		t.Errorf("total_resources = %d, want 0", report.TotalResources)
	}
}

func TestComputeBlastRadius_ScoreCappedAt100(t *testing.T) {
	var changes []ResourceChange
	for i := 0; i < 50; i++ {
		changes = append(changes, ResourceChange{
			Address: "aws_rds_instance.db",
			Type:    "aws_rds_instance",
			Change:  Change{Actions: []string{"delete"}},
		})
	}
	plan := &TerraformPlan{ResourceChanges: changes}
	report := ComputeBlastRadius(plan, defaultWeights)
	if report.Score != 100 {
		t.Errorf("score = %f, want 100 (capped)", report.Score)
	}
	if report.Level != models.RiskLevelHigh {
		t.Errorf("level = %q, want HIGH", report.Level)
	}
}

func TestClassifyLevel(t *testing.T) {
	tests := []struct {
		score float64
		want  models.RiskLevel
	}{
		{0, models.RiskLevelLow},
		{24, models.RiskLevelLow},
		{24.9, models.RiskLevelLow},
		{25, models.RiskLevelMedium},
		{50, models.RiskLevelMedium},
		{74.9, models.RiskLevelMedium},
		{75, models.RiskLevelHigh},
		{100, models.RiskLevelHigh},
	}
	for _, tt := range tests {
		got := classifyLevel(tt.score)
		if got != tt.want {
			t.Errorf("classifyLevel(%f) = %q, want %q", tt.score, got, tt.want)
		}
	}
}

func TestComputeBlastRadius_SpecExample(t *testing.T) {
	// Verify the scoring algorithm with a multi-resource plan containing
	// different action types, resource weights, and dependency bonuses.
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			// delete aws_rds_instance: 5.0 * 5.0 * (1+0.1*2) = 30.0
			{Address: "aws_rds_instance.a", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_rds_instance.b", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			{Address: "aws_rds_instance.c", Type: "aws_rds_instance", Change: Change{Actions: []string{"delete"}}},
			// update aws_vpc: 2.0 * 4.0 * (1+0.1*1) = 8.8
			{Address: "aws_vpc.a", Type: "aws_vpc", Change: Change{Actions: []string{"update"}}},
			{Address: "aws_vpc.b", Type: "aws_vpc", Change: Change{Actions: []string{"update"}}},
			// create aws_s3_bucket x5: 1.0 * 2.0 * (1+0.1*4) = 2.8
			{Address: "aws_s3_bucket.a", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.b", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.c", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.d", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			{Address: "aws_s3_bucket.e", Type: "aws_s3_bucket", Change: Change{Actions: []string{"create"}}},
			// update aws_security_group x3: 2.0 * 3.0 * (1+0.1*2) = 7.2
			{Address: "aws_security_group.a", Type: "aws_security_group", Change: Change{Actions: []string{"update"}}},
			{Address: "aws_security_group.b", Type: "aws_security_group", Change: Change{Actions: []string{"update"}}},
			{Address: "aws_security_group.c", Type: "aws_security_group", Change: Change{Actions: []string{"update"}}},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)

	// rds(3 delete): 5.0*5.0*(1+0.2)=30 each; vpc(2 update): 2.0*4.0*(1+0.1)=8.8 each
	// s3(5 create): 1.0*2.0*(1+0.4)=2.8 each; sg(3 update): 2.0*3.0*(1+0.2)=7.2 each
	expectedRaw := 3*5.0*5.0*(1+0.1*2) + 2*2.0*4.0*(1+0.1*1) + 5*1.0*2.0*(1+0.1*4) + 3*2.0*3.0*(1+0.1*2)
	expectedScore := expectedRaw / 10.0
	if diff := report.Score - expectedScore; diff > 0.001 || diff < -0.001 {
		t.Errorf("score = %f, want %f", report.Score, expectedScore)
	}
	if report.Level != models.RiskLevelLow {
		t.Errorf("level = %q, want LOW for score %f", report.Level, report.Score)
	}
	if report.Deletes != 3 {
		t.Errorf("deletes = %d, want 3", report.Deletes)
	}
	if report.Updates != 5 {
		t.Errorf("updates = %d, want 5", report.Updates)
	}
	if report.Creates != 5 {
		t.Errorf("creates = %d, want 5", report.Creates)
	}
	if report.TotalResources != 13 {
		t.Errorf("total_resources = %d, want 13", report.TotalResources)
	}
}

func TestComputeBlastRadius_ResourceRiskFields(t *testing.T) {
	plan := &TerraformPlan{
		ResourceChanges: []ResourceChange{
			{
				Address: "aws_s3_bucket.test",
				Type:    "aws_s3_bucket",
				Change:  Change{Actions: []string{"delete"}},
			},
		},
	}
	report := ComputeBlastRadius(plan, defaultWeights)
	if len(report.Resources) != 1 {
		t.Fatalf("resources count = %d, want 1", len(report.Resources))
	}
	r := report.Resources[0]
	if r.Address != "aws_s3_bucket.test" {
		t.Errorf("address = %q, want %q", r.Address, "aws_s3_bucket.test")
	}
	if r.Action != "delete" {
		t.Errorf("action = %q, want %q", r.Action, "delete")
	}
	// 5.0 * 2.0 * 1.0 = 10.0
	if r.RiskScore != 10.0 {
		t.Errorf("risk_score = %f, want 10.0", r.RiskScore)
	}
}

func TestPrimaryAction(t *testing.T) {
	tests := []struct {
		actions []string
		want    string
	}{
		{[]string{"create"}, "create"},
		{[]string{"delete"}, "delete"},
		{[]string{"update"}, "update"},
		{[]string{"read"}, "read"},
		{[]string{"no-op"}, "no-op"},
		{[]string{"delete", "create"}, "replace"},
		{[]string{"create", "delete"}, "replace"},
		{nil, "no-op"},
		{[]string{}, "no-op"},
	}
	for _, tt := range tests {
		got := primaryAction(tt.actions)
		if got != tt.want {
			t.Errorf("primaryAction(%v) = %q, want %q", tt.actions, got, tt.want)
		}
	}
}

func TestParsePlanJSON_AllFixtures(t *testing.T) {
	fixtures := []struct {
		name string
		path string
	}{
		{"safe_create", "../../policies/testdata/plan_safe_create/plan.json"},
		{"risky_delete", "../../policies/testdata/plan_risky_delete/plan.json"},
		{"blocked_wildcard", "../../policies/testdata/plan_blocked_wildcard/plan.json"},
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			plan, err := ParsePlanJSON(f.path)
			if err != nil {
				t.Fatalf("failed to parse %s: %v", f.path, err)
			}
			if plan.FormatVersion == "" {
				t.Error("format_version is empty")
			}
			if len(plan.ResourceChanges) == 0 {
				t.Error("no resource_changes found")
			}
			// Verify round-trip: marshal back and compare
			data, err := json.Marshal(plan)
			if err != nil {
				t.Fatalf("failed to marshal: %v", err)
			}
			plan2, err := ParsePlanJSONBytes(data)
			if err != nil {
				t.Fatalf("failed to re-parse: %v", err)
			}
			if len(plan2.ResourceChanges) != len(plan.ResourceChanges) {
				t.Errorf("round-trip resource count mismatch: %d vs %d",
					len(plan2.ResourceChanges), len(plan.ResourceChanges))
			}
		})
	}
}
