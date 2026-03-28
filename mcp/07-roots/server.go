package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerSecureFileTool(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "secure_read_file",
		Description: "Read a file, but only if the path is within one of the client's declared roots",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"filepath": {
					"type": "string",
					"description": "Absolute path to the file (e.g. /Users/alice/project/main.go)"
				}
			},
			"required": ["filepath"]
		}`),
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			Filepath string `json:"filepath"`
		}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, err
		}

		// Step 1: Ask the client which roots (workspace directories) it has declared.
		rootsRes, err := req.Session.ListRoots(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to list roots: %w", err)
		}

		// Step 2: Verify the requested path falls inside one of the allowed roots.
		allowed := false
		var allowedURIs []string

		for _, root := range rootsRes.Roots {
			// root.URI is typically "file:///Users/alice/my-project"
			allowedURIs = append(allowedURIs, root.URI)
			if strings.HasPrefix("file://"+args.Filepath, root.URI) {
				allowed = true
				break
			}
		}

		if !allowed {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf(
							"Access denied: %q is not under any declared root.\nAllowed roots: %v",
							args.Filepath, allowedURIs,
						),
					},
				},
			}, nil
		}

		// Step 3: Path is authorised — return (simulated) file content.
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("(simulated content of %s)", args.Filepath),
				},
			},
		}, nil
	})
}
