package test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var mcpToolNames = []string{
	"terraform_plan",
	"terraform_apply",
	"kubectl_plan",
	"kubectl_apply",
	"blast_radius",
	"check_policy",
	"state_list",
	"approve_operation",
}

func TestDocsStayAlignedOnSurfaceAndWorkflow(t *testing.T) {
	repoRoot := filepath.Clean(filepath.Join(".."))

	cases := []struct {
		name     string
		relPath  string
		required []string
	}{
		{
			name:    "README",
			relPath: "README.md",
			required: []string{
				"terraform",
				"opentofu",
				"kubectl",
				"path shim",
			},
		},
		{
			name:    "getting started",
			relPath: filepath.Join("docs", "getting-started.md"),
			required: []string{
				"terraform",
				"opentofu",
				"kubectl",
				"path shim",
			},
		},
		{
			name:    "architecture",
			relPath: filepath.Join("docs", "architecture.md"),
			required: []string{
				"terraform",
				"kubectl",
				"path shim",
			},
		},
		{
			name:    "mcp integration",
			relPath: filepath.Join("docs", "mcp-integration.md"),
			required: []string{
				"terraform",
				"kubectl",
				"mcp",
			},
		},
	}

	countPattern := regexp.MustCompile(`(?i)\b(8|eight)\s+tools?\b`)

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(repoRoot, tc.relPath)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", tc.relPath, err)
			}
			text := strings.ToLower(string(data))

			if !countPattern.MatchString(text) {
				t.Fatalf("%s does not describe the MCP surface as 8 tools", tc.relPath)
			}

			for _, phrase := range tc.required {
				if !strings.Contains(text, phrase) {
					t.Fatalf("%s does not contain required phrase %q", tc.relPath, phrase)
				}
			}
		})
	}
}

func TestDocsMentionAllRegisteredMCPTools(t *testing.T) {
	repoRoot := filepath.Clean(filepath.Join(".."))
	paths := []string{
		"README.md",
		filepath.Join("docs", "mcp-integration.md"),
	}

	for _, relPath := range paths {
		relPath := relPath
		t.Run(relPath, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(repoRoot, relPath))
			if err != nil {
				t.Fatalf("read %s: %v", relPath, err)
			}
			text := strings.ToLower(string(data))
			for _, toolName := range mcpToolNames {
				if !strings.Contains(text, strings.ToLower(toolName)) {
					t.Fatalf("%s does not mention MCP tool %q", relPath, toolName)
				}
			}
		})
	}
}
