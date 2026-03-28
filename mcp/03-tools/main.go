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
	server := mcp.NewServer(&mcp.Implementation{Name: "tools-demo-server", Version: "1.0.0"}, nil)
	registerTools(server)

	// ------------------------------------------
	// Client setup + in-memory connection
	// ------------------------------------------
	client := mcp.NewClient(&mcp.Implementation{Name: "tools-demo-client", Version: "1.0.0"}, nil)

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
	// List all registered tools
	// ------------------------------------------
	fmt.Println("=== Available tools ===")
	toolsRes, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		log.Fatalf("ListTools: %v", err)
	}
	for _, t := range toolsRes.Tools {
		fmt.Printf("  %-12s %s\n", t.Name, t.Description)
	}

	// ------------------------------------------
	// Call: add
	// ------------------------------------------
	fmt.Println("\n>>> add(15.5, 4.5)")
	res1, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "add",
		Arguments: map[string]any{"a": 15.5, "b": 4.5},
	})
	if err != nil {
		log.Fatalf("CallTool add: %v", err)
	}
	printResult(res1)

	// ------------------------------------------
	// Call: subtract
	// ------------------------------------------
	fmt.Println("\n>>> subtract(100, 37)")
	res2, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "subtract",
		Arguments: map[string]any{"a": 100.0, "b": 37.0},
	})
	if err != nil {
		log.Fatalf("CallTool subtract: %v", err)
	}
	printResult(res2)

	// ------------------------------------------
	// Call: read_log with a non-existent file (demonstrates IsError handling)
	// ------------------------------------------
	fmt.Println("\n>>> read_log(missing_file.log)")
	res3, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "read_log",
		Arguments: map[string]any{"filename": "missing_file.log"},
	})
	if err != nil {
		log.Fatalf("CallTool read_log: %v", err)
	}
	if res3.IsError {
		fmt.Println("<<< Tool returned an error (IsError=true):")
	}
	printResult(res3)
}

func printResult(res *mcp.CallToolResult) {
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Printf("<<< %s\n", tc.Text)
		}
	}
}
