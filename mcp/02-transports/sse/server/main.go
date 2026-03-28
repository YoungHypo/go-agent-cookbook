package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// GlobalDB simulates a shared database accessible across all user sessions.
type GlobalDB struct {
	mu   sync.Mutex
	data map[string]string
}

// This program is an MCP server that communicates over HTTP using Server-Sent Events (SSE).
// It uses a factory pattern so each connecting client gets its own isolated server instance,
// while still sharing a common database with proper concurrency control.
//
// Start the server, then connect with the SSE client:
//
//	go run ./02-transports/sse/server/
//	go run ./02-transports/sse/client/
func main() {
	db := &GlobalDB{data: make(map[string]string)}

	// serverFactory is called once per client connection.
	// It creates a fresh *mcp.Server for that client and can capture
	// per-connection data (e.g. userID from request headers).
	serverFactory := func(req *http.Request) *mcp.Server {
		userID := req.Header.Get("X-User-ID")
		if userID == "" {
			userID = "anonymous"
		}

		srv := mcp.NewServer(&mcp.Implementation{Name: "sse-multi-tenant-server", Version: "1.0"}, nil)

		// write_user_data is scoped to this connection: the handler closes
		// over userID so it always writes to the correct user's slot.
		srv.AddTool(&mcp.Tool{
			Name:        "write_user_data",
			Description: "Write a value into the current user's data slot",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"data": { "type": "string", "description": "Value to store" }
				},
				"required": ["data"]
			}`),
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args struct {
				Data string `json:"data"`
			}
			if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
				return nil, fmt.Errorf("schema validation failed: %w", err)
			}

			// Use a mutex because multiple sessions share the same db.
			db.mu.Lock()
			db.data[userID] = args.Data
			db.mu.Unlock()

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Stored data for user %q: %s", userID, args.Data)},
				},
			}, nil
		})

		return srv
	}

	sseHandler := mcp.NewSSEHandler(serverFactory, nil)
	http.Handle("/sse", sseHandler)

	fmt.Println("SSE server listening on http://localhost:8080/sse")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("ListenAndServe: %v\n", err)
	}
}
