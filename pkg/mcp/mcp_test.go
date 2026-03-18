package mcp

import (
	"context"
	"encoding/json"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/policy"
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

	if len(rpcResp.Result.Tools) != 6 {
		t.Errorf("expected 6 tools, got %d", len(rpcResp.Result.Tools))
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

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshaling JSON: %v", err)
	}
	return b
}
