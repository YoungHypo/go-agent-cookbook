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
	server := mcp.NewServer(&mcp.Implementation{Name: "prompts-demo-server", Version: "1.0.0"}, nil)
	registerPrompts(server)

	// ------------------------------------------
	// Client setup + in-memory connection
	// ------------------------------------------
	client := mcp.NewClient(&mcp.Implementation{Name: "prompts-demo-client", Version: "1.0.0"}, nil)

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

	// ------------------------------------------
	// List all prompts
	// ------------------------------------------
	fmt.Println("=== ListPrompts ===")
	listRes, err := clientSession.ListPrompts(ctx, nil)
	if err != nil {
		log.Fatalf("ListPrompts: %v", err)
	}
	for _, p := range listRes.Prompts {
		fmt.Printf("  %s — %s\n", p.Name, p.Description)
		for _, arg := range p.Arguments {
			required := "optional"
			if arg.Required {
				required = "required"
			}
			fmt.Printf("    arg: %-14s (%s)\n", arg.Name, required)
		}
	}

	// ------------------------------------------
	// GetPrompt: Go security review
	// ------------------------------------------
	fmt.Println("\n=== GetPrompt: Go + security ===")
	res1, err := clientSession.GetPrompt(ctx, &mcp.GetPromptParams{
		Name: "expert_code_reviewer",
		Arguments: map[string]string{
			"language":   "go",
			"focus_area": "security",
		},
	})
	if err != nil {
		log.Fatalf("GetPrompt: %v", err)
	}
	printPromptResult(res1)

	// ------------------------------------------
	// GetPrompt: Python with default focus_area
	// ------------------------------------------
	fmt.Println("\n=== GetPrompt: Python (no focus_area → default) ===")
	res2, err := clientSession.GetPrompt(ctx, &mcp.GetPromptParams{
		Name:      "expert_code_reviewer",
		Arguments: map[string]string{"language": "python"},
	})
	if err != nil {
		log.Fatalf("GetPrompt: %v", err)
	}
	printPromptResult(res2)
}

func printPromptResult(res *mcp.GetPromptResult) {
	fmt.Printf("Description: %s\n", res.Description)
	for i, msg := range res.Messages {
		tc, ok := msg.Content.(*mcp.TextContent)
		if !ok {
			continue
		}
		fmt.Printf("Message[%d] role=%s:\n  %s\n", i, msg.Role, tc.Text)
	}
}
