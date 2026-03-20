package intercept

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/safoinme/palisade/internal/config"
)

// HookServer handles Claude Code PreToolUse HTTP hooks.
type HookServer struct {
	cfg *config.Config
}

// NewHookServer creates a new HookServer.
func NewHookServer(cfg *config.Config) *HookServer {
	return &HookServer{cfg: cfg}
}

type hookRequest struct {
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
}

type bashInput struct {
	Command string `json:"command"`
}

type hookResponse struct {
	PermissionDecision string      `json:"permissionDecision"`
	Message            string      `json:"message,omitempty"`
	UpdatedInput       interface{} `json:"updatedInput,omitempty"`
}

type claudeHTTPHookResponse struct {
	HookSpecificOutput struct {
		HookEventName            string                 `json:"hookEventName"`
		PermissionDecision       string                 `json:"permissionDecision"`
		PermissionDecisionReason string                 `json:"permissionDecisionReason,omitempty"`
		UpdatedInput             map[string]interface{} `json:"updatedInput,omitempty"`
	} `json:"hookSpecificOutput"`
}

// BashDecision is the normalized result of evaluating a Bash command for
// Palisade-managed routing.
type BashDecision struct {
	PermissionDecision string
	Reason             string
	UpdatedCommand     string
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// Handler returns an http.Handler with the hook and health endpoints.
func (h *HookServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /hooks/claude-code", h.handleHook)
	mux.HandleFunc("GET /health", h.handleHealth)
	return mux
}

func (h *HookServer) handleHook(w http.ResponseWriter, r *http.Request) {
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if toolNameRaw, ok := raw["tool_name"]; ok {
		var toolName string
		if err := json.Unmarshal(toolNameRaw, &toolName); err != nil {
			http.Error(w, `{"error":"invalid tool_name"}`, http.StatusBadRequest)
			return
		}

		if toolName != "Bash" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var toolInput map[string]interface{}
		if err := json.Unmarshal(raw["tool_input"], &toolInput); err != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		command, _ := toolInput["command"].(string)
		if command == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		decision := DecideBashCommand(command)
		if decision.PermissionDecision == "" || (decision.PermissionDecision == "allow" && decision.UpdatedCommand == "" && decision.Reason == "") {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var resp claudeHTTPHookResponse
		resp.HookSpecificOutput.HookEventName = "PreToolUse"
		resp.HookSpecificOutput.PermissionDecision = decision.PermissionDecision
		resp.HookSpecificOutput.PermissionDecisionReason = decision.Reason
		if decision.UpdatedCommand != "" {
			resp.HookSpecificOutput.UpdatedInput = map[string]interface{}{
				"command": decision.UpdatedCommand,
			}
		}
		writeJSON(w, resp)
		return
	}

	var req hookRequest
	reqBytes, err := json.Marshal(raw)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	if err := json.Unmarshal(reqBytes, &req); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	// Only intercept Bash tool calls
	if req.Tool != "Bash" {
		writeJSON(w, hookResponse{PermissionDecision: "allow"})
		return
	}

	var input bashInput
	if err := json.Unmarshal(req.Input, &input); err != nil {
		writeJSON(w, hookResponse{PermissionDecision: "allow"})
		return
	}

	decision := DecideBashCommand(input.Command)
	resp := hookResponse{PermissionDecision: decision.PermissionDecision}
	if decision.Reason != "" {
		resp.Message = decision.Reason
	}
	if decision.UpdatedCommand != "" {
		resp.UpdatedInput = bashInput{Command: decision.UpdatedCommand}
	}
	writeJSON(w, resp)
}

func (h *HookServer) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, healthResponse{Status: "ok", Version: "0.1.0"})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// DecideBashCommand decides whether Palisade should allow, rewrite, or deny a
// Bash command before the agent executes it.
func DecideBashCommand(command string) BashDecision {
	parsed := ParseCommand(command)

	switch parsed.Tool {
	case "terraform", "tofu":
		toolName := parsed.Tool
		switch parsed.Subcommand {
		case "apply", "destroy", "import":
			return BashDecision{
				PermissionDecision: "deny",
				Reason:             "Use palisade to run " + toolName + " " + parsed.Subcommand + ". Run: palisade plan --dir .",
			}
		case "plan":
			return BashDecision{
				PermissionDecision: "allow",
				UpdatedCommand:     "palisade plan --dir .",
			}
		}
	case "kubectl":
		switch parsed.Subcommand {
		case "apply", "delete", "replace":
			return BashDecision{
				PermissionDecision: "deny",
				Reason:             "Use palisade to run kubectl " + parsed.Subcommand + ". Run: palisade plan --tool kubectl --dir .",
			}
		case "patch", "scale", "drain", "cordon", "taint":
			return BashDecision{
				PermissionDecision: "deny",
				Reason:             "kubectl " + parsed.Subcommand + " is a destructive operation. Use palisade for safe infrastructure changes.",
			}
		}
	case "palisade":
		return BashDecision{PermissionDecision: "allow"}
	}

	return BashDecision{PermissionDecision: "allow"}
}
