package mcp

import (
	"fmt"

	"github.com/mark3labs/mcp-go/server"

	"github.com/palisade-dev/palisade/internal/config"
	"github.com/palisade-dev/palisade/pkg/audit"
	"github.com/palisade-dev/palisade/pkg/policy"
)

// Server wraps an MCP server exposing Palisade tools for AI agent integration.
type Server struct {
	mcpServer    *server.MCPServer
	cfg          *config.Config
	policyEngine *policy.Engine
	store        *audit.Store
	logger       *audit.Logger
}

// NewServer creates a new MCP server with all Palisade tools registered.
func NewServer(cfg *config.Config, policyEngine *policy.Engine, store *audit.Store, logger *audit.Logger) *Server {
	s := &Server{
		cfg:          cfg,
		policyEngine: policyEngine,
		store:        store,
		logger:       logger,
	}

	s.mcpServer = server.NewMCPServer(
		"palisade",
		"0.1.0",
		server.WithToolCapabilities(false),
	)

	s.registerTools()
	return s
}

// Start begins serving in the specified mode ("stdio" or "http").
func (s *Server) Start(mode string) error {
	switch mode {
	case "stdio":
		return server.ServeStdio(s.mcpServer)
	case "http":
		addr := fmt.Sprintf("%s:%d", s.cfg.Server.Host, s.cfg.Server.Port)
		httpServer := server.NewStreamableHTTPServer(s.mcpServer)
		return httpServer.Start(addr)
	default:
		return fmt.Errorf("unsupported server mode: %s (use \"stdio\" or \"http\")", mode)
	}
}

// MCPServer returns the underlying mcp-go server for testing.
func (s *Server) MCPServer() *server.MCPServer {
	return s.mcpServer
}
