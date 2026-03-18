package policy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/palisade-dev/palisade/pkg/models"
)

func testPoliciesDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "policies")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("policies directory not found: %v", err)
	}
	return dir
}

func readTestPlan(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "policies", "testdata", name, "plan.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading test plan %s: %v", name, err)
	}
	return data
}

func TestLoadPolicies(t *testing.T) {
	dir := testPoliciesDir(t)
	policies, err := LoadPolicies(dir)
	if err != nil {
		t.Fatalf("LoadPolicies: %v", err)
	}

	if len(policies) != 10 {
		t.Errorf("expected 10 policies, got %d", len(policies))
		for name := range policies {
			t.Logf("  loaded: %s", name)
		}
	}

	if _, ok := policies["policy_test.rego"]; ok {
		t.Error("_test.rego file should be excluded")
	}
}

func TestEvaluateSafeCreate(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := readTestPlan(t, "plan_safe_create")
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	for _, r := range reports {
		if r.Result == models.PolicyResultFail {
			t.Errorf("policy %s: unexpected fail: %v", r.Name, r.Messages)
		}
		if r.Result == models.PolicyResultApprovalRequired {
			t.Errorf("policy %s: unexpected approval_required: %v", r.Name, r.Messages)
		}
	}
}

func TestEvaluateRiskyDelete(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := readTestPlan(t, "plan_risky_delete")
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	foundApproval := false
	for _, r := range reports {
		if r.Result == models.PolicyResultFail {
			t.Errorf("policy %s: unexpected fail: %v", r.Name, r.Messages)
		}
		if r.Name == "block_database_deletion" {
			if r.Result != models.PolicyResultApprovalRequired {
				t.Errorf("block_database_deletion: expected approval_required, got %s", r.Result)
			}
			foundApproval = true
		}
	}
	if !foundApproval {
		t.Error("expected block_database_deletion policy in results")
	}
}

func TestEvaluateBlockedWildcard(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := readTestPlan(t, "plan_blocked_wildcard")
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	foundDeny := false
	for _, r := range reports {
		if r.Name == "block_wildcard_iam" {
			if r.Result != models.PolicyResultFail {
				t.Errorf("block_wildcard_iam: expected fail, got %s", r.Result)
			}
			if len(r.Messages) == 0 {
				t.Error("block_wildcard_iam: expected messages")
			}
			foundDeny = true
		}
	}
	if !foundDeny {
		t.Error("expected block_wildcard_iam policy in results")
	}
}

func TestBundleHashConsistency(t *testing.T) {
	dir := testPoliciesDir(t)
	e1, err := NewEngine(dir, "")
	if err != nil {
		t.Fatalf("NewEngine 1: %v", err)
	}
	e2, err := NewEngine(dir, "")
	if err != nil {
		t.Fatalf("NewEngine 2: %v", err)
	}

	if e1.BundleHash() != e2.BundleHash() {
		t.Errorf("bundle hashes differ: %s vs %s", e1.BundleHash(), e2.BundleHash())
	}
	if len(e1.BundleHash()) != 64 {
		t.Errorf("expected 64-char hex hash, got %d chars", len(e1.BundleHash()))
	}
}

func TestEvaluateEmptyPlan(t *testing.T) {
	engine, err := NewEngine(testPoliciesDir(t), "")
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	planJSON := []byte(`{"resource_changes": []}`)
	reports, err := engine.Evaluate(planJSON, nil)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	for _, r := range reports {
		if r.Result != models.PolicyResultPass {
			t.Errorf("policy %s: expected pass with empty plan, got %s", r.Name, r.Result)
		}
	}
}
