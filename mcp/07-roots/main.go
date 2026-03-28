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
		&mcp.Implementation{Name: "roots-demo-server", Version: "1.0.0"},
		nil,
	)
	registerSecureFileTool(server)

	// ------------------------------------------
	// Client setup: declare allowed roots before
	// connecting so the server can query them.
	// ------------------------------------------
	client := mcp.NewClient(
		&mcp.Implementation{Name: "roots-demo-client", Version: "1.0.0"},
		nil,
	)

	client.AddRoots(
		&mcp.Root{URI: "file:///Users/testuser/my-project", Name: "my-project"},
		&mcp.Root{URI: "file:///Users/testuser/my-project/src", Name: "src"},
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

	// ------------------------------------------
	// Test 1: path inside an allowed root → OK
	// ------------------------------------------
	fmt.Println("=== Test 1: path inside allowed root ===")
	callAndPrint(ctx, clientSession, "/Users/testuser/my-project/src/main.go")

	// ------------------------------------------
	// Test 2: system path → denied
	// ------------------------------------------
	fmt.Println("\n=== Test 2: system path /etc/passwd ===")
	callAndPrint(ctx, clientSession, "/etc/passwd")

	// ------------------------------------------
	// Test 3: adjacent directory → denied
	// ------------------------------------------
	fmt.Println("\n=== Test 3: adjacent path ~/.ssh/id_rsa ===")
	callAndPrint(ctx, clientSession, "/Users/testuser/.ssh/id_rsa")
}

func callAndPrint(ctx context.Context, session *mcp.ClientSession, filepath string) {
	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "secure_read_file",
		Arguments: map[string]any{"filepath": filepath},
	})
	if err != nil {
		log.Fatalf("CallTool: %v", err)
	}

	status := "OK"
	if res.IsError {
		status = "DENIED"
	}
	fmt.Printf("  path: %s\n  status: %s\n", filepath, status)
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Printf("  message: %s\n", tc.Text)
		}
	}
}
