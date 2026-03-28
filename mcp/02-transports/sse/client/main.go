package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This client demonstrates how to connect to an MCP server via SSE (Server-Sent Events)
// transport over HTTP.
//
// SSE transport is used when the MCP server runs as a standalone HTTP service rather
// than as a subprocess. The client sends requests via HTTP POST and receives responses
// (and server-initiated notifications) through a long-lived SSE stream.
//
// Usage:
//  1. Start the SSE server in one terminal:
//     go run ./02-transports/sse/server/
//  2. Run this client in another terminal:
//     go run ./02-transports/sse/client/
func main() {
	ctx := context.Background()

	// SSEClientTransport connects to an HTTP SSE endpoint.
	// The server must already be running before this client starts.
	transport := &mcp.SSEClientTransport{
		Endpoint: "http://localhost:8080/sse",
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "sse-demo-client", Version: "1.0.0"}, nil)

	clientSession, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("client connect: %v\n\nMake sure the SSE server is running:\n  go run ./02-transports/sse/server/", err)
	}
	defer clientSession.Close()

	// ------------------------------------------
	// List available tools
	// ------------------------------------------
	fmt.Println(">>> ListTools")
	toolsRes, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		log.Fatalf("ListTools: %v", err)
	}
	for _, t := range toolsRes.Tools {
		fmt.Printf("  - %s: %s\n", t.Name, t.Description)
	}

	// ------------------------------------------
	// Write data for "alice"
	// The server identifies the user via the X-User-ID header.
	// SSEClientTransport does not support custom headers directly in this SDK version,
	// so the server falls back to userID = "anonymous" for unauthenticated clients.
	// ------------------------------------------
	fmt.Println("\n>>> CallTool: write_user_data")
	res, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "write_user_data",
		Arguments: map[string]any{"data": "hello from the SSE client"},
	})
	if err != nil {
		log.Fatalf("CallTool: %v", err)
	}
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Printf("<<< %s\n", tc.Text)
		}
	}
}
