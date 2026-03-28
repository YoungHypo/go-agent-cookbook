package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This client demonstrates how to connect to an MCP server via stdio transport.
//
// The client spawns the stdio server as a subprocess and communicates with it
// through the process's stdin/stdout pipes. This is how real MCP hosts (Claude
// Desktop, Cursor, VS Code) connect to local MCP servers.
//
// Usage:
//  1. Build the server binary first:
//     go build -o /tmp/mcp-stdio-server ./02-transports/stdio/server/
//  2. Run this client (it will launch the server automatically):
//     go run ./02-transports/stdio/client/
func main() {
	ctx := context.Background()

	// Locate the server binary. We look for it next to this binary first,
	// then fall back to the project-relative path used after a manual build.
	serverBin := findServerBinary()

	fmt.Printf("Spawning stdio server: %s\n", serverBin)

	// CommandTransport starts the given command and connects via its stdin/stdout.
	transport := &mcp.CommandTransport{
		Command: exec.Command(serverBin),
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "stdio-demo-client", Version: "1.0.0"}, nil)

	clientSession, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	// ------------------------------------------
	// List available tools
	// ------------------------------------------
	fmt.Println("\n>>> ListTools")
	toolsRes, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		log.Fatalf("ListTools: %v", err)
	}
	for _, t := range toolsRes.Tools {
		fmt.Printf("  - %s: %s\n", t.Name, t.Description)
	}

	// ------------------------------------------
	// Call the "add" tool
	// ------------------------------------------
	fmt.Println("\n>>> CallTool: add(3, 7)")
	res, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "add",
		Arguments: map[string]any{"a": 3.0, "b": 7.0},
	})
	if err != nil {
		log.Fatalf("CallTool add: %v", err)
	}
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Printf("<<< %s\n", tc.Text)
		}
	}

	// ------------------------------------------
	// Call the "subtract" tool
	// ------------------------------------------
	fmt.Println("\n>>> CallTool: subtract(100, 42)")
	res2, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "subtract",
		Arguments: map[string]any{"a": 100.0, "b": 42.0},
	})
	if err != nil {
		log.Fatalf("CallTool subtract: %v", err)
	}
	for _, c := range res2.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Printf("<<< %s\n", tc.Text)
		}
	}
}

// findServerBinary returns the path to the stdio server binary.
// It checks /tmp/mcp-stdio-server (the suggested build output) first,
// then tries to build it on-the-fly if the source tree is present.
func findServerBinary() string {
	candidate := "/tmp/mcp-stdio-server"
	if runtime.GOOS == "windows" {
		candidate = filepath.Join(os.TempDir(), "mcp-stdio-server.exe")
	}

	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}

	// Try to build the server on the fly.
	fmt.Println("Server binary not found at", candidate, "- building it now...")
	build := exec.Command("go", "build", "-o", candidate, "go-agent-cookbook/mcp/02-transports/stdio/server")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		log.Fatalf("Failed to build server: %v\n\nPlease run manually:\n  go build -o %s ./02-transports/stdio/server/", err, candidate)
	}
	return candidate
}
