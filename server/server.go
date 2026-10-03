// Package server initializes the MCP server.
package server

import (
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// ServerName is the host mcp.toml id. Tools are exposed as github__issues_list.
const ServerName = "github"

// ServerVersion is overwritten at link time (-X github.com/shotah/github-mcp/server.ServerVersion=...).
var ServerVersion = "0.1.0"

// New creates a stdio MCP server with tool capabilities.
func New(opts ...mcpserver.ServerOption) *mcpserver.MCPServer {
	all := make([]mcpserver.ServerOption, 0, 1+len(opts))
	all = append(all, mcpserver.WithToolCapabilities(true))
	all = append(all, opts...)
	return mcpserver.NewMCPServer(ServerName, ServerVersion, all...)
}
