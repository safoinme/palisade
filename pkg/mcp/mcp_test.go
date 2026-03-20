package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"

	"github.com/safoinme/palisade/internal/config"
	"github.com/safoinme/palisade/pkg/audit"
	"github.com/safoinme/palisade/pkg/models"
	"github.com/safoinme/palisade/pkg/policy"
	"github.com/safoinme/palisade/pkg/tool"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := &config.Config{
		BlastRadius: config.BlastRadiusConfig{
			AutoApproveBelow:   10,
			RequireReviewAbove: 50,
		},
		Approval: config.ApprovalConfig{},
		Server: config.ServerConfig{
			Host: "localhost",
			Port: 8080,
		},
	}

	engine, err := policy.NewEngine("", "")
	if err != nil {
		t.Fatalf("creating policy engine: %v", err)
	}

	return NewServer(cfg, engine, nil, nil)
}

func TestNewServer(t *testing.T) {
	s := testServer(t)
	if s == nil {
		t.Fatal("expected non-nil server")
	}
	if s.mcpServer == nil {
		t.Fatal("expected non-nil mcp server")
	}
}

func TestToolRegistration(t *testing.T) {
	s := testServer(t)

	// List tools via the MCP protocol
	ctx := context.Background()
	response := s.mcpServer.HandleMessage(ctx, mustJSON(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-03-26",
			"clientInfo": map[string]any{
				"name":    "test-client",
				"version": "1.0.0",
			},
			"capabilities": map[string]any{},
		},
	}))
	if response == nil {
		t.Fatal("expected initialize response")
	}

	// Now list tools
	response = s.mcpServer.HandleMessage(ctx, mustJSON(t, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
		"params":  map[string]any{},
	}))
	if response == nil {
		t.Fatal("expected tools/list response")
	}

	// Parse response to get tools
	respBytes, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshaling response: %v", err)
	}

	var rpcResp struct {
		Result struct {
			Tools []mcplib.Tool `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(respBytes, &rpcResp); err != nil {
		t.Fatalf("unmarshaling response: %v", err)
	}

	expectedTools := map[string]bool{
		"terraform_plan":    false,
		"terraform_apply":   false,
		"blast_radius":      false,
		"check_policy":      false,
		"state_list":        false,
		"approve_operation": false,
	}

	for _, tool := range rpcResp.Result.Tools {
		if _, ok := expectedTools[tool.Name]; ok {
			expectedTools[tool.Name] = true
		}
	}

	for name, found := range expectedTools {
		if !found {
			t.Errorf("tool %q not registered", name)
		}
	}

	if len(rpcResp.Result.Tools) != 8 {
		t.Errorf("expected 8 tools, got %d", len(rpcResp.Result.Tools))
	}
}

func TestToolAnnotations(t *testing.T) {
	tests := []struct {
		name            string
		toolFunc        func() mcplib.Tool
		wantReadOnly    bool
		wantDestructive bool
	}{
		{"terraform_plan", terraformPlanTool, true, false},
		{"terraform_apply", terraformApplyTool, false, true},
		{"blast_radius", blastRadiusTool, true, false},
		{"check_policy", checkPolicyTool, true, false},
		{"state_list", stateListTool, true, false},
		{"approve_operation", approveOperationTool, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := tt.toolFunc()

			if tool.Annotations.ReadOnlyHint == nil {
				t.Fatal("ReadOnlyHint is nil")
			}
			if *tool.Annotations.ReadOnlyHint != tt.wantReadOnly {
				t.Errorf("ReadOnlyHint = %v, want %v", *tool.Annotations.ReadOnlyHint, tt.wantReadOnly)
			}

			if tool.Annotations.DestructiveHint == nil {
				t.Fatal("DestructiveHint is nil")
			}
			if *tool.Annotations.DestructiveHint != tt.wantDestructive {
				t.Errorf("DestructiveHint = %v, want %v", *tool.Annotations.DestructiveHint, tt.wantDestructive)
			}
		})
	}
}

func TestErrorResponseFormat(t *testing.T) {
	result := toolError("something went wrong")
	if !result.IsError {
		t.Error("expected IsError to be true")
	}
	if len(result.Content) == 0 {
		t.Fatal("expected content in error response")
	}
}

func TestBlastRadiusHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleBlastRadius(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func TestCheckPolicyHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleCheckPolicy(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func TestStateListHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleStateList(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

func TestApproveOperationHandler_MissingParam(t *testing.T) {
	s := testServer(t)
	req := mcplib.CallToolRequest{}
	result, err := s.handleApproveOperation(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error result for missing parameter")
	}
}

type stubTool struct {
	name       tool.ToolName
	planJSON   []byte
	planFile   string
	normalized *tool.NormalizedPlan
	apply      *tool.ApplyResult
}

func (s stubTool) Name() tool.ToolName { return s.name }

func (s stubTool) Plan(context.Context, tool.PlanOptions) ([]byte, string, error) {
	return s.planJSON, s.planFile, nil
}

func (s stubTool) Apply(context.Context, tool.ApplyOptions) (*tool.ApplyResult, error) {
	if s.apply != nil {
		return s.apply, nil
	}
	return &tool.ApplyResult{Success: true}, nil
}

func (s stubTool) ParsePlan([]byte) (*tool.NormalizedPlan, error) {
	if s.normalized == nil {
		return &tool.NormalizedPlan{Tool: s.name}, nil
	}
	return s.normalized, nil
}

func (s stubTool) StatePull(context.Context, string) ([]byte, error) { return nil, nil }
func (s stubTool) IsDangerous(string) bool                           { return false }
func (s stubTool) DetectProject(string) bool                         { return true }

func TestPlanHandlersReturnParityAcrossTools(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		normalized    *tool.NormalizedPlan
		wantDecision  string
		wantApproval  bool
		wantLevel     string
		policyFlavour string
	}{
		{
			name: "allow",
			normalized: &tool.NormalizedPlan{
				Tool: tool.ToolTerraform,
				ResourceChanges: []tool.NormalizedChange{{
					Address:      "aws_s3_bucket.safe",
					ResourceType: "safe",
					Action:       tool.ActionCreate,
					Provider:     "aws",
				}},
			},
			wantDecision:  "ALLOW",
			wantApproval:  false,
			wantLevel:     "LOW",
			policyFlavour: "none",
		},
		{
			name: "approval required",
			normalized: &tool.NormalizedPlan{
				Tool: tool.ToolTerraform,
				ResourceChanges: []tool.NormalizedChange{{
					Address:      "aws_s3_bucket.review",
					ResourceType: "safe",
					Action:       tool.ActionCreate,
					Provider:     "aws",
				}},
			},
			wantDecision:  "REVIEW",
			wantApproval:  true,
			wantLevel:     "LOW",
			policyFlavour: "approve",
		},
		{
			name: "blocked",
			normalized: &tool.NormalizedPlan{
				Tool: tool.ToolTerraform,
				ResourceChanges: []tool.NormalizedChange{{
					Address:      "aws_s3_bucket.blocked",
					ResourceType: "safe",
					Action:       tool.ActionCreate,
					Provider:     "aws",
				}},
			},
			wantDecision:  "BLOCK",
			wantApproval:  false,
			wantLevel:     "LOW",
			policyFlavour: "deny",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := testServer(t)
			srv.cfg.BlastRadius.ResourceWeights = map[string]float64{"critical": 100}
			srv.cfg.Kubectl.ResourceWeights = map[string]float64{"critical": 100}
			srv.policyEngine = policyEngineForFlavour(t, tc.policyFlavour)

			planJSON := []byte(fmt.Sprintf(`{"scenario":%q}`, tc.name))
			terraformStub := stubTool{
				name:       tool.ToolTerraform,
				planJSON:   planJSON,
				planFile:   filepath.Join(t.TempDir(), "terraform.tfplan"),
				normalized: tc.normalized,
			}
			kubectlNormalized := *tc.normalized
			kubectlNormalized.Tool = tool.ToolKubectl
			kubectlStub := stubTool{
				name:       tool.ToolKubectl,
				planJSON:   planJSON,
				planFile:   filepath.Join(t.TempDir(), "kubectl.plan"),
				normalized: &kubectlNormalized,
			}

			srv.registry = tool.NewRegistry().
				Register(terraformStub).
				Register(kubectlStub)

			workingDir := t.TempDir()

			tfResult, err := srv.handleTerraformPlan(context.Background(), mcplib.CallToolRequest{
				Params: mcplib.CallToolParams{
					Name: "terraform_plan",
					Arguments: map[string]any{
						"working_dir": workingDir,
					},
				},
			})
			if err != nil {
				t.Fatalf("terraform plan handler: %v", err)
			}
			if tfResult.IsError {
				t.Fatalf("terraform plan returned error result: %#v", tfResult)
			}

			k8sResult, err := srv.handleKubectlPlan(context.Background(), mcplib.CallToolRequest{
				Params: mcplib.CallToolParams{
					Name: "kubectl_plan",
					Arguments: map[string]any{
						"working_dir": workingDir,
					},
				},
			})
			if err != nil {
				t.Fatalf("kubectl plan handler: %v", err)
			}
			if k8sResult.IsError {
				t.Fatalf("kubectl plan returned error result: %#v", k8sResult)
			}

			tfPayload := decodeToolResult(t, tfResult)
			k8sPayload := decodeToolResult(t, k8sResult)

			assertSharedMCPFields(t, tfPayload, k8sPayload, tc.wantDecision, tc.wantApproval, tc.wantLevel)
		})
	}
}

func TestApplyHandlersRejectNonApprovedOperations(t *testing.T) {
	t.Parallel()

	store, err := audit.NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	op := models.NewOperation("terraform", t.TempDir(), "default")
	if err := store.SaveOperation(op); err != nil {
		t.Fatalf("save op: %v", err)
	}

	srv := testServer(t)
	srv.store = store

	for _, tc := range []struct {
		name string
		call func(context.Context, mcplib.CallToolRequest) (*mcplib.CallToolResult, error)
	}{
		{name: "terraform", call: srv.handleTerraformApply},
		{name: "kubectl", call: srv.handleKubectlApply},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := tc.call(context.Background(), mcplib.CallToolRequest{
				Params: mcplib.CallToolParams{
					Name: "apply",
					Arguments: map[string]any{
						"operation_id": op.ID,
					},
				},
			})
			if err != nil {
				t.Fatalf("apply handler: %v", err)
			}
			if !result.IsError {
				t.Fatalf("expected error result, got %#v", result)
			}
			text := textContent(t, result)
			if !strings.Contains(text, "not approved") {
				t.Fatalf("expected rejection message to mention not approved, got %q", text)
			}
		})
	}
}

func policyEngineForFlavour(t *testing.T, flavour string) *policy.Engine {
	t.Helper()

	switch flavour {
	case "", "none":
		engine, err := policy.NewEngine("", "")
		if err != nil {
			t.Fatalf("new policy engine: %v", err)
		}
		return engine
	case "approve", "deny":
		dir := t.TempDir()
		ruleName := "approve"
		if flavour == "deny" {
			ruleName = "deny"
		}
		content := fmt.Sprintf(`package palisade.terraform
import rego.v1

%[1]s contains msg if {
	msg := "%[1]s policy triggered"
}
`, ruleName)
		if err := os.WriteFile(filepath.Join(dir, "policy.rego"), []byte(content), 0o644); err != nil {
			t.Fatalf("write policy rego: %v", err)
		}

		engine, err := policy.NewEngine("", dir)
		if err != nil {
			t.Fatalf("new policy engine with %s rule: %v", flavour, err)
		}
		return engine
	default:
		t.Fatalf("unknown policy flavour %q", flavour)
		return nil
	}
}

func decodeToolResult(t *testing.T, result *mcplib.CallToolResult) map[string]any {
	t.Helper()

	payload := map[string]any{}
	if err := json.Unmarshal([]byte(textContent(t, result)), &payload); err != nil {
		t.Fatalf("decode tool result: %v", err)
	}
	return payload
}

func textContent(t *testing.T, result *mcplib.CallToolResult) string {
	t.Helper()

	if len(result.Content) == 0 {
		t.Fatal("expected tool result content")
	}
	text, ok := result.Content[0].(mcplib.TextContent)
	if !ok {
		t.Fatalf("expected text content, got %T", result.Content[0])
	}
	return text.Text
}

func assertSharedMCPFields(t *testing.T, terraformPayload, kubectlPayload map[string]any, wantDecision string, wantApproval bool, wantLevel string) {
	t.Helper()

	if terraformPayload["tool"] != "terraform" {
		t.Fatalf("terraform tool = %v, want terraform", terraformPayload["tool"])
	}
	if kubectlPayload["tool"] != "kubectl" {
		t.Fatalf("kubectl tool = %v, want kubectl", kubectlPayload["tool"])
	}

	if terraformPayload["decision"] != wantDecision || kubectlPayload["decision"] != wantDecision {
		t.Fatalf("decision mismatch: terraform=%v kubectl=%v want %s", terraformPayload["decision"], kubectlPayload["decision"], wantDecision)
	}
	if terraformPayload["approval_required"] != wantApproval || kubectlPayload["approval_required"] != wantApproval {
		t.Fatalf("approval_required mismatch: terraform=%v kubectl=%v want %v", terraformPayload["approval_required"], kubectlPayload["approval_required"], wantApproval)
	}

	if terraformPayload["plan_hash"] != kubectlPayload["plan_hash"] {
		t.Fatalf("plan_hash mismatch: terraform=%v kubectl=%v", terraformPayload["plan_hash"], kubectlPayload["plan_hash"])
	}
	if terraformPayload["blast_radius"] == nil || kubectlPayload["blast_radius"] == nil {
		t.Fatal("expected blast_radius payloads")
	}
	if !reflect.DeepEqual(terraformPayload["blast_radius"], kubectlPayload["blast_radius"]) {
		t.Fatalf("blast_radius mismatch: terraform=%v kubectl=%v", terraformPayload["blast_radius"], kubectlPayload["blast_radius"])
	}
	if !reflect.DeepEqual(terraformPayload["policy_results"], kubectlPayload["policy_results"]) {
		t.Fatalf("policy_results mismatch: terraform=%v kubectl=%v", terraformPayload["policy_results"], kubectlPayload["policy_results"])
	}

	terraformBlast := terraformPayload["blast_radius"].(map[string]any)
	kubectlBlast := kubectlPayload["blast_radius"].(map[string]any)
	if terraformBlast["level"] != wantLevel || kubectlBlast["level"] != wantLevel {
		t.Fatalf("blast_radius level mismatch: terraform=%v kubectl=%v want %s", terraformBlast["level"], kubectlBlast["level"], wantLevel)
	}

	if terraformPayload["operation_id"] == "" || kubectlPayload["operation_id"] == "" {
		t.Fatal("expected operation ids")
	}
	if terraformPayload["operation_id"] == kubectlPayload["operation_id"] {
		t.Fatal("expected distinct operation ids for separate requests")
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshaling JSON: %v", err)
	}
	return b
}
