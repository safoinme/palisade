package intercept

import (
	"encoding/json"
	"net/http"

	"github.com/palisade-dev/palisade/internal/config"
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
	var req hookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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

	parsed := ParseCommand(input.Command)

	switch parsed.Tool {
	case "terraform":
		switch parsed.Subcommand {
		case "apply", "destroy", "import":
			writeJSON(w, hookResponse{
				PermissionDecision: "deny",
				Message:            "Use palisade to run terraform " + parsed.Subcommand + ". Run: palisade plan --dir .",
			})
			return
		case "plan":
			writeJSON(w, hookResponse{
				PermissionDecision: "allow",
				UpdatedInput:       bashInput{Command: "palisade plan --dir ."},
			})
			return
		}
	case "palisade":
		writeJSON(w, hookResponse{PermissionDecision: "allow"})
		return
	}

	writeJSON(w, hookResponse{PermissionDecision: "allow"})
}

func (h *HookServer) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, healthResponse{Status: "ok", Version: "0.1.0"})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
