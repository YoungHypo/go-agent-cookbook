package main

import (
	"go-agent-cookbook/mcp/shared"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerTools registers the three math/file tools onto the given server.
// The tool implementations live in the shared package so they can be reused
// by the transport demos in chapter 02.
func registerTools(server *mcp.Server) {
	server.AddTool(shared.AddTool, shared.AddToolHandler)
	server.AddTool(shared.SubtractTool, shared.SubtractToolHandler)
	server.AddTool(shared.ReadLogTool, shared.ReadLogToolHandler)
}
