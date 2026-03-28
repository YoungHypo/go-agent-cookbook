package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerResources(server *mcp.Server) {
	// ------------------------------------------
	// 1. Static resource: fixed URI
	//    The client requests this exact URI every time.
	// ------------------------------------------
	server.AddResource(&mcp.Resource{
		URI:         "config://app/settings",
		Name:        "App Settings",
		Description: "Global application configuration: environment, version, feature flags",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		// Simulate reading a config file.
		settings := `{"env": "production", "version": "1.2.0", "maintenance_mode": false}`

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: req.Params.URI, Text: settings},
			},
		}, nil
	})

	// ------------------------------------------
	// 2. Dynamic resource template: URI with path variables
	//    The client fills in {user_id} to request a specific user's profile.
	// ------------------------------------------
	server.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "db://users/{user_id}/profile",
		Name:        "User Profile",
		Description: "Fetch a user's profile by user_id",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		// The client sends the fully expanded URI, e.g. "db://users/1001/profile".
		// We extract the user_id from the path manually here.
		uri := req.Params.URI
		parts := strings.Split(uri, "/")
		if len(parts) < 5 {
			return nil, fmt.Errorf("invalid resource URI: %s", uri)
		}
		userID := parts[4]

		// Simulate a database lookup.
		profile := fmt.Sprintf(
			"User ID: %s\nRole: admin\nStatus: active\nLast Login: 2026-03-24",
			userID,
		)

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: uri, Text: profile},
			},
		}, nil
	})
}
