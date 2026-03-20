package tool

import (
	"context"
	"encoding/json"
	"fmt"
)

// ToolName identifies a supported infrastructure tool.
type ToolName string

const (
	ToolTerraform ToolName = "terraform"
	ToolKubectl   ToolName = "kubectl"
)

// Action represents a change action on a resource.
type Action string

const (
	ActionCreate  Action = "create"
	ActionUpdate  Action = "update"
	ActionDelete  Action = "delete"
	ActionReplace Action = "replace"
	ActionRead    Action = "read"
	ActionNoOp    Action = "no-op"
)

// NormalizedChange represents a single resource change in a tool-agnostic format.
type NormalizedChange struct {
	Address      string          `json:"address"`
	ResourceType string          `json:"resource_type"`
	Action       Action          `json:"action"`
	Provider     string          `json:"provider"`
	Before       json.RawMessage `json:"before,omitempty"`
	After        json.RawMessage `json:"after,omitempty"`
}

// NormalizedPlan is a tool-agnostic representation of an infrastructure change plan.
type NormalizedPlan struct {
	Tool            ToolName           `json:"tool"`
	ResourceChanges []NormalizedChange `json:"resource_changes"`
	RawJSON         json.RawMessage    `json:"raw_json,omitempty"`
}

// PlanOptions configures how a plan is generated.
type PlanOptions struct {
	Dir      string
	Vars     map[string]string
	VarFiles []string
	Targets  []string
}

// ApplyOptions configures how an apply is executed.
type ApplyOptions struct {
	Dir      string
	PlanFile string
}

// ApplyResult contains the outcome of an apply operation.
type ApplyResult struct {
	Success   bool
	Added     int
	Changed   int
	Destroyed int
	Output    string
	Errors    []string
}

// Tool defines the only v1 extension seam for supported infrastructure tools.
// New first-class tools should implement this interface rather than introducing
// new plugin or adapter layers.
type Tool interface {
	// Name returns the tool's identifier.
	Name() ToolName

	// Plan generates an execution plan and returns its JSON representation.
	Plan(ctx context.Context, opts PlanOptions) (planJSON []byte, planFile string, err error)

	// Apply executes a previously generated plan.
	Apply(ctx context.Context, opts ApplyOptions) (*ApplyResult, error)

	// ParsePlan parses raw plan output into a NormalizedPlan.
	ParsePlan(data []byte) (*NormalizedPlan, error)

	// StatePull retrieves the current state for the given directory.
	StatePull(ctx context.Context, dir string) ([]byte, error)

	// IsDangerous returns true if the given subcommand is destructive.
	IsDangerous(subcommand string) bool

	// DetectProject returns true if the directory contains files for this tool.
	DetectProject(dir string) bool
}

var validActions = map[Action]struct{}{
	ActionCreate:  {},
	ActionUpdate:  {},
	ActionDelete:  {},
	ActionReplace: {},
	ActionRead:    {},
	ActionNoOp:    {},
}

// ValidateNormalizedPlan rejects malformed normalized plans before they reach
// scoring or policy evaluation.
func ValidateNormalizedPlan(plan *NormalizedPlan) error {
	if plan == nil {
		return fmt.Errorf("normalized plan is nil")
	}
	if plan.Tool == "" {
		return fmt.Errorf("normalized plan missing tool")
	}
	for i, change := range plan.ResourceChanges {
		if change.Address == "" {
			return fmt.Errorf("resource_changes[%d] missing address", i)
		}
		if change.ResourceType == "" {
			return fmt.Errorf("resource_changes[%d] missing resource_type", i)
		}
		if _, ok := validActions[change.Action]; !ok {
			return fmt.Errorf("resource_changes[%d] has invalid action %q", i, change.Action)
		}
		if change.Provider == "" {
			return fmt.Errorf("resource_changes[%d] missing provider", i)
		}
	}
	return nil
}
