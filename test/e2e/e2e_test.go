package e2e

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/safoinme/palisade/internal/config"
	"github.com/safoinme/palisade/pkg/analyze"
	"github.com/safoinme/palisade/pkg/audit"
	"github.com/safoinme/palisade/pkg/decide"
	"github.com/safoinme/palisade/pkg/models"
	"github.com/safoinme/palisade/pkg/policy"
	"github.com/safoinme/palisade/pkg/signing"
	"github.com/safoinme/palisade/pkg/tool"
)

func TestFullPipelineTerraform(t *testing.T) {
	// Use the safe-create test fixture as a mock plan output
	planJSON, err := os.ReadFile(filepath.Join("..", "..", "policies", "testdata", "plan_safe_create", "plan.json"))
	if err != nil {
		t.Skipf("skipping: %v", err)
	}

	cfg := config.DefaultConfig()

	// Parse plan
	tfTool := tool.NewTerraformTool("")
	normalizedPlan, err := tfTool.ParsePlan(planJSON)
	if err != nil {
		t.Fatalf("ParsePlan: %v", err)
	}

	if normalizedPlan.Tool != tool.ToolTerraform {
		t.Errorf("expected tool %q, got %q", tool.ToolTerraform, normalizedPlan.Tool)
	}

	// Analyze blast radius
	blastReport := analyze.ComputeBlastRadiusFromNormalized(normalizedPlan, cfg.BlastRadius.ResourceWeights)
	if blastReport.Level != models.RiskLevelLow {
		t.Errorf("expected LOW risk for safe-create, got %s (score: %.1f)", blastReport.Level, blastReport.Score)
	}

	// Policy evaluation
	engine, err := policy.NewEngine(filepath.Join("..", "..", "policies"), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	policyResults, err := engine.Evaluate(planJSON, map[string]interface{}{
		"change_count_threshold": cfg.Policies.ChangeCountThreshold,
		"required_tags":          cfg.Policies.RequiredTags,
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	// Decision
	decision := decide.Evaluate(blastReport, policyResults, &cfg.BlastRadius, "default", &cfg.Approval)
	if decision.Decision != decide.Allow {
		t.Errorf("expected ALLOW for safe-create, got %s", decision.Decision)
	}
}

func TestFullPipelineTerraformBlock(t *testing.T) {
	planJSON, err := os.ReadFile(filepath.Join("..", "..", "policies", "testdata", "plan_blocked_wildcard", "plan.json"))
	if err != nil {
		t.Skipf("skipping: %v", err)
	}

	cfg := config.DefaultConfig()

	engine, err := policy.NewEngine(filepath.Join("..", "..", "policies"), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	policyResults, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	tfTool := tool.NewTerraformTool("")
	normalizedPlan, _ := tfTool.ParsePlan(planJSON)
	blastReport := analyze.ComputeBlastRadiusFromNormalized(normalizedPlan, cfg.BlastRadius.ResourceWeights)

	decision := decide.Evaluate(blastReport, policyResults, &cfg.BlastRadius, "default", &cfg.Approval)
	if decision.Decision != decide.Block {
		t.Errorf("expected BLOCK for wildcard IAM, got %s", decision.Decision)
	}
}

func TestFullPipelineKubectl(t *testing.T) {
	cfg := config.DefaultConfig()

	// Create a kubectl-style dry-run JSON output (what kubectl actually produces)
	kubectlOutput := `{
		"kind": "List",
		"apiVersion": "v1",
		"items": [
			{
				"apiVersion": "apps/v1",
				"kind": "Deployment",
				"metadata": {"name": "nginx", "namespace": "web"}
			},
			{
				"apiVersion": "v1",
				"kind": "Service",
				"metadata": {"name": "nginx-svc", "namespace": "web"}
			}
		]
	}`

	k8sTool := tool.NewKubectlTool(tool.KubectlOpts{})
	normalizedPlan, err := k8sTool.ParsePlan([]byte(kubectlOutput))
	if err != nil {
		t.Fatalf("ParsePlan: %v", err)
	}

	if normalizedPlan.Tool != tool.ToolKubectl {
		t.Errorf("expected tool %q, got %q", tool.ToolKubectl, normalizedPlan.Tool)
	}

	if len(normalizedPlan.ResourceChanges) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(normalizedPlan.ResourceChanges))
	}

	// Analyze with kubectl weights
	blastReport := analyze.ComputeBlastRadiusFromNormalized(normalizedPlan, cfg.Kubectl.ResourceWeights)
	if blastReport.Level == models.RiskLevelHigh {
		t.Errorf("safe kubectl deploy should not be HIGH risk, score: %.1f", blastReport.Score)
	}
}

func TestFullPipelineKubectlPolicy(t *testing.T) {
	// Test policy evaluation with kubectl-style normalized plan JSON
	planJSON, err := os.ReadFile(filepath.Join("..", "..", "policies", "testdata", "plan_kubectl_deploy", "plan.json"))
	if err != nil {
		t.Skipf("skipping: %v", err)
	}

	engine, err := policy.NewEngine(filepath.Join("..", "..", "policies"), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	policyResults, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	// Safe deploy should not trigger any deny rules
	for _, r := range policyResults {
		if r.Result == models.PolicyResultFail {
			t.Errorf("policy %s unexpectedly failed: %v", r.Name, r.Messages)
		}
	}
}

func TestToolAutoDetection(t *testing.T) {
	reg := tool.NewRegistry()
	reg = reg.Register(tool.NewTerraformTool(""))
	reg = reg.Register(tool.NewKubectlTool(tool.KubectlOpts{}))

	// Directory with .tf file
	tfDir := t.TempDir()
	os.WriteFile(filepath.Join(tfDir, "main.tf"), []byte("resource {}"), 0644)

	detected, err := reg.Detect(tfDir)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}
	if detected.Name() != tool.ToolTerraform {
		t.Errorf("expected terraform, got %s", detected.Name())
	}

	// Directory with K8s manifest
	k8sDir := t.TempDir()
	os.WriteFile(filepath.Join(k8sDir, "deploy.yaml"), []byte("apiVersion: apps/v1\nkind: Deployment\n"), 0644)

	detected, err = reg.Detect(k8sDir)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}
	if detected.Name() != tool.ToolKubectl {
		t.Errorf("expected kubectl, got %s", detected.Name())
	}
}

func TestApprovalWorkflow(t *testing.T) {
	dir := t.TempDir()

	store, err := audit.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// Create operation
	op := models.NewOperation("terraform", dir, "production")
	op.PlanHash = "abc123"
	op.Status = models.OperationStatusPendingApproval
	store.SaveOperation(op)

	// Generate signing key
	keyPath, err := signing.GenerateKeyFile(dir)
	if err != nil {
		t.Fatalf("GenerateKeyFile: %v", err)
	}
	if keyPath == "" {
		t.Fatal("empty key path")
	}

	// Resolve key
	signingKey, err := signing.ResolveSigningKey(dir)
	if err != nil {
		t.Fatalf("ResolveSigningKey: %v", err)
	}

	// Generate token
	token, err := audit.GenerateToken(op, "e2e-test", 1*60e9, signingKey)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	if token.PlanHash != op.PlanHash {
		t.Errorf("token plan hash mismatch")
	}

	// Verify token
	if err := audit.VerifyToken(token, op, "", signingKey); err != nil {
		t.Fatalf("VerifyToken: %v", err)
	}
}

func TestAuditLogIntegrity(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "audit.jsonl")

	logger, err := audit.NewLogger(logPath)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	// Log multiple entries
	for i := 0; i < 5; i++ {
		entry := models.NewAuditEntry(models.EventTypePlanCompleted, "op_test123", "")
		if err := logger.Log(entry); err != nil {
			t.Fatalf("Log: %v", err)
		}
	}

	// Verify hash chain
	if err := logger.Verify(); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

func TestNormalizedPlanJSON(t *testing.T) {
	planJSON, err := os.ReadFile(filepath.Join("..", "..", "policies", "testdata", "plan_kubectl_deploy", "plan.json"))
	if err != nil {
		t.Skipf("skipping: %v", err)
	}

	// Verify it round-trips through JSON
	var raw map[string]interface{}
	if err := json.Unmarshal(planJSON, &raw); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if raw["tool"] != "kubectl" {
		t.Errorf("expected tool kubectl, got %v", raw["tool"])
	}

	changes, ok := raw["resource_changes"].([]interface{})
	if !ok {
		t.Fatal("expected resource_changes array")
	}
	if len(changes) == 0 {
		t.Error("expected non-empty resource_changes")
	}
}

func TestRegistryWithConfig(t *testing.T) {
	cfg := config.DefaultConfig()

	reg := tool.NewRegistry()
	reg = reg.Register(tool.NewTerraformTool(cfg.Terraform.BinaryPath))
	reg = reg.Register(tool.NewKubectlTool(tool.KubectlOpts{
		BinaryPath: cfg.Kubectl.BinaryPath,
		Context:    cfg.Kubectl.Context,
		Namespace:  cfg.Kubectl.Namespace,
		DryRunMode: cfg.Kubectl.DryRunMode,
	}))

	all := reg.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(all))
	}

	_, err := reg.Get(tool.ToolTerraform)
	if err != nil {
		t.Errorf("terraform not found: %v", err)
	}

	_, err = reg.Get(tool.ToolKubectl)
	if err != nil {
		t.Errorf("kubectl not found: %v", err)
	}
}

// Verify Tool interface compliance at compile time.
var (
	_ tool.Tool = (*tool.TerraformTool)(nil)
	_ tool.Tool = (*tool.KubectlTool)(nil)
	_ context.Context // prevent unused import
)
