package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerDeployTool(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "deploy_service",
		Description: "Deploy a service to a target environment; asks the user to confirm before proceeding",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"service": {
					"type": "string",
					"description": "Service name (e.g. user-api, payment-service)"
				},
				"environment": {
					"type": "string",
					"enum": ["dev", "staging", "production"],
					"description": "Target deployment environment"
				}
			},
			"required": ["service", "environment"]
		}`),
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			Service     string `json:"service"`
			Environment string `json:"environment"`
		}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, err
		}

		fmt.Printf("[server] deploying %s to %s — requesting user confirmation\n",
			args.Service, args.Environment)

		// ------------------------------------------
		// Elicit: pause execution and ask the client
		// to collect input from the user.
		// The call blocks until the user responds.
		// ------------------------------------------
		result, err := req.Session.Elicit(ctx, &mcp.ElicitParams{
			Message: fmt.Sprintf(
				"About to deploy [%s] to [%s]. Please confirm and provide deployment details.",
				args.Service, args.Environment,
			),
			// RequestedSchema defines the form fields shown to the user.
			// Only flat (non-nested) properties are supported.
			RequestedSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"confirm_service": map[string]any{
						"type":        "string",
						"description": "Re-type the service name to confirm",
					},
					"deploy_reason": map[string]any{
						"type":        "string",
						"description": "Reason for this deployment (added to audit log)",
					},
				},
				"required": []string{"confirm_service", "deploy_reason"},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("elicit call failed: %w", err)
		}

		switch result.Action {
		case "accept":
			confirmService, _ := result.Content["confirm_service"].(string)
			deployReason, _ := result.Content["deploy_reason"].(string)

			if confirmService != args.Service {
				return &mcp.CallToolResult{
					IsError: true,
					Content: []mcp.Content{
						&mcp.TextContent{
							Text: fmt.Sprintf(
								"deployment aborted: confirmed service name %q does not match requested %q",
								confirmService, args.Service,
							),
						},
					},
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf(
							"deployment succeeded\nservice: %s\nenvironment: %s\nreason: %s",
							args.Service, args.Environment, deployReason,
						),
					},
				},
			}, nil

		case "decline":
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: "deployment cancelled: user declined"},
				},
			}, nil

		default: // "cancel" or unknown
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: "deployment paused: user closed the dialog without responding"},
				},
			}, nil
		}
	})
}
