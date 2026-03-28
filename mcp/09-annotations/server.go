package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func boolPtr(b bool) *bool { return &b }

func registerAnnotatedTools(server *mcp.Server) {
	// ------------------------------------------
	// Tool 1: read-only database query
	// Agents can call this freely without user confirmation.
	// ------------------------------------------
	server.AddTool(&mcp.Tool{
		Name:        "query_database",
		Description: "Query a user record from the database (read-only, no side effects)",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"user_id": {"type": "string", "description": "User ID to look up"}
			},
			"required": ["user_id"]
		}`),
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:  true,           // does not modify any state
			OpenWorldHint: boolPtr(false), // only touches internal DB, no external calls
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			UserID string `json:"user_id"`
		}
		json.Unmarshal(req.Params.Arguments, &args)

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("user %s → {name: Alice, role: admin, status: active}", args.UserID),
				},
			},
		}, nil
	})

	// ------------------------------------------
	// Tool 2: destructive record deletion
	// Agents SHOULD ask the user for confirmation before calling this.
	// ------------------------------------------
	server.AddTool(&mcp.Tool{
		Name:        "delete_record",
		Description: "Permanently delete a database record — this action is irreversible",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"record_id": {"type": "string", "description": "ID of the record to delete"}
			},
			"required": ["record_id"]
		}`),
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: boolPtr(true), // irreversible — agent should confirm with user
			IdempotentHint:  false,         // calling twice may produce an error
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			RecordID string `json:"record_id"`
		}
		json.Unmarshal(req.Params.Arguments, &args)

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("record %s permanently deleted", args.RecordID)},
			},
		}, nil
	})

	// ------------------------------------------
	// Tool 3: idempotent notification sender
	// Safe to retry — duplicate notifications are de-duplicated server-side.
	// ------------------------------------------
	server.AddTool(&mcp.Tool{
		Name:        "send_notification",
		Description: "Send a status notification email; duplicate sends are de-duplicated",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"email":   {"type": "string", "description": "Recipient email address"},
				"message": {"type": "string", "description": "Notification body"}
			},
			"required": ["email", "message"]
		}`),
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: boolPtr(false), // not destructive, just sends email
			IdempotentHint:  true,           // safe to retry
			OpenWorldHint:   boolPtr(true),  // calls an external mail service
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			Email   string `json:"email"`
			Message string `json:"message"`
		}
		json.Unmarshal(req.Params.Arguments, &args)

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("email sent to %s: %s", args.Email, args.Message)},
			},
		}, nil
	})
}
