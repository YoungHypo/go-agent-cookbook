package main

import (
	"context"
	"log"

	"go-agent-cookbook/mcp/shared"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This program is an MCP server that communicates over stdin/stdout.
// It is designed to be spawned as a subprocess by an MCP client (e.g. an IDE,
// Claude Desktop, or the stdio client in this chapter).
func main() {
	ctx := context.Background()

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "stdio-math-server",
		Version: "1.0.0",
	}, nil)

	// Register tools from the shared package.
	server.AddTool(shared.AddTool, shared.AddToolHandler)
	server.AddTool(shared.SubtractTool, shared.SubtractToolHandler)
	server.AddTool(shared.ReadLogTool, shared.ReadLogToolHandler)

	log.Println("MCP stdio server started. Registered tools: add, subtract, read_log")

	// StdioTransport reads JSON-RPC messages from stdin and writes to stdout.
	// The process stays alive until the client closes the connection.
	transport := &mcp.StdioTransport{}

	session, err := server.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("server connect: %v", err)
	}

	// Wait blocks until the client disconnects.
	session.Wait()
}
