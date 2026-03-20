package tool

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
)

// BuildPolicyInput constructs the canonical policy input envelope:
//   - tool: selected tool name
//   - normalized: validated tool-agnostic plan
//   - raw: raw tool output
//
// For compatibility with existing policies, Terraform/OpenTofu inputs preserve
// their raw top-level fields, while kubectl exposes normalized resource_changes
// at the top level.
func BuildPolicyInput(data []byte, toolName ToolName, normalized *NormalizedPlan) ([]byte, error) {
	if err := ValidateNormalizedPlan(normalized); err != nil {
		return nil, err
	}

	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing raw plan JSON: %w", err)
	}

	envelope := map[string]any{
		"tool":       string(toolName),
		"normalized": normalized,
		"raw":        raw,
	}

	switch toolName {
	case ToolKubectl:
		envelope["resource_changes"] = normalized.ResourceChanges
	default:
		if rawMap, ok := raw.(map[string]any); ok {
			for key, value := range rawMap {
				if _, exists := envelope[key]; !exists {
					envelope[key] = value
				}
			}
		}
		if _, exists := envelope["resource_changes"]; !exists {
			envelope["resource_changes"] = normalized.ResourceChanges
		}
	}

	result, err := json.Marshal(envelope)
	if err != nil {
		return nil, fmt.Errorf("marshaling policy input: %w", err)
	}
	return result, nil
}

// ComputePlanHash returns the hex-encoded SHA-256 hash of plan data.
func ComputePlanHash(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash[:])
}
