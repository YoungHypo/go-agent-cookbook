package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	// ------------------------------------------
	// Server setup
	// ------------------------------------------
	server := mcp.NewServer(
		&mcp.Implementation{Name: "elicitation-demo-server", Version: "1.0.0"},
		nil,
	)
	registerDeployTool(server)

	// ------------------------------------------
	// Client setup: the ElicitationHandler simulates
	// three different user responses via a shared
	// scenario variable captured in the closure.
	// ------------------------------------------
	scenario := 1

	client := mcp.NewClient(
		&mcp.Implementation{Name: "elicitation-demo-client", Version: "1.0.0"},
		&mcp.ClientOptions{
			// In a real IDE or agent UI this handler would display a form.
			// Here we simulate user behaviour programmatically.
			ElicitationHandler: func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				fmt.Printf("\n[client] elicit request received\n")
				fmt.Printf("[client]   message: %s\n", req.Params.Message)

				switch scenario {
				case 1:
					// User fills in the form correctly and clicks Accept.
					fmt.Println("[client]   action: accept (correct service name)")
					return &mcp.ElicitResult{
						Action: "accept",
						Content: map[string]any{
							"confirm_service": "user-api",
							"deploy_reason":   "fix issue #1234 — user login bug",
						},
					}, nil

				case 2:
					// User accidentally types the wrong service name.
					fmt.Println("[client]   action: accept (wrong service name)")
					return &mcp.ElicitResult{
						Action: "accept",
						Content: map[string]any{
							"confirm_service": "wrong-service-name",
							"deploy_reason":   "test deploy",
						},
					}, nil

				case 3:
					// User clicks Decline.
					fmt.Println("[client]   action: decline")
					return &mcp.ElicitResult{Action: "decline"}, nil
				}

				return &mcp.ElicitResult{Action: "cancel"}, nil
			},
		},
	)

	// ------------------------------------------
	// In-memory connection
	// ------------------------------------------
	t1, t2 := mcp.NewInMemoryTransports()

	serverSession, err := server.Connect(ctx, t1, nil)
	if err != nil {
		log.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	clientSession, err := client.Connect(ctx, t2, nil)
	if err != nil {
		log.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	deploy := func(service, env string) {
		res, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
			Name:      "deploy_service",
			Arguments: map[string]any{"service": service, "environment": env},
		})
		if err != nil {
			log.Fatalf("CallTool: %v", err)
		}
		label := "result"
		if res.IsError {
			label = "error"
		}
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				fmt.Printf("[client]   %s: %s\n", label, tc.Text)
			}
		}
	}

	// ------------------------------------------
	// Scenario 1: user confirms correctly → OK
	// ------------------------------------------
	fmt.Println("\n=== Scenario 1: user confirms correctly ===")
	scenario = 1
	deploy("user-api", "staging")

	// ------------------------------------------
	// Scenario 2: user types wrong service name
	// ------------------------------------------
	fmt.Println("\n=== Scenario 2: user types wrong service name ===")
	scenario = 2
	deploy("payment-service", "production")

	// ------------------------------------------
	// Scenario 3: user declines
	// ------------------------------------------
	fmt.Println("\n=== Scenario 3: user declines ===")
	scenario = 3
	deploy("data-pipeline", "production")
}
