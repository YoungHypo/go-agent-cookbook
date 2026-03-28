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
	// Server + client setup
	// ------------------------------------------
	server := mcp.NewServer(
		&mcp.Implementation{Name: "annotations-demo-server", Version: "1.0.0"},
		nil,
	)
	registerAnnotatedTools(server)

	client := mcp.NewClient(
		&mcp.Implementation{Name: "annotations-demo-client", Version: "1.0.0"},
		nil,
	)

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
	// Step 1: list tools and inspect annotations
	// ------------------------------------------
	fmt.Println("=== ListTools + Annotations ===")
	toolsRes, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		log.Fatalf("ListTools: %v", err)
	}

	for _, tool := range toolsRes.Tools {
		fmt.Printf("\n  tool: %s\n", tool.Name)
		fmt.Printf("  desc: %s\n", tool.Description)
		if a := tool.Annotations; a != nil {
			fmt.Printf("  ReadOnly=%v  Idempotent=%v", a.ReadOnlyHint, a.IdempotentHint)
			if a.DestructiveHint != nil {
				fmt.Printf("  Destructive=%v", *a.DestructiveHint)
			}
			if a.OpenWorldHint != nil {
				fmt.Printf("  OpenWorld=%v", *a.OpenWorldHint)
			}
			fmt.Println()
		}
	}

	// ------------------------------------------
	// Step 2: call each tool
	// ------------------------------------------
	fmt.Println("\n=== Calling read-only tool: query_database ===")
	r1, _ := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "query_database",
		Arguments: map[string]any{"user_id": "U-1001"},
	})
	printResult(r1)

	fmt.Println("\n=== Calling destructive tool: delete_record ===")
	fmt.Println("  (an agent should confirm with the user because DestructiveHint=true)")
	r2, _ := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "delete_record",
		Arguments: map[string]any{"record_id": "REC-9527"},
	})
	printResult(r2)

	fmt.Println("\n=== Calling idempotent tool: send_notification (called twice) ===")
	for i := 1; i <= 2; i++ {
		fmt.Printf("  call #%d:\n", i)
		r, _ := clientSession.CallTool(ctx, &mcp.CallToolParams{
			Name:      "send_notification",
			Arguments: map[string]any{"email": "user@example.com", "message": "your order has shipped"},
		})
		printResult(r)
	}
}

func printResult(res *mcp.CallToolResult) {
	if res == nil {
		fmt.Println("  (nil result)")
		return
	}
	label := "  result"
	if res.IsError {
		label = "  error"
	}
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Printf("%s: %s\n", label, tc.Text)
		}
	}
}
