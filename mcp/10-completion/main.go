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
	// Server setup: attach the completion handler
	// ------------------------------------------
	server := mcp.NewServer(
		&mcp.Implementation{Name: "completion-demo-server", Version: "1.0.0"},
		&mcp.ServerOptions{
			CompletionHandler: buildCompletionHandler(),
		},
	)
	registerCompletablePrompt(server)

	// ------------------------------------------
	// Client setup
	// ------------------------------------------
	client := mcp.NewClient(
		&mcp.Implementation{Name: "completion-demo-client", Version: "1.0.0"},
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

	// Helper to print completion results.
	complete := func(argName, prefix string) {
		res, err := clientSession.Complete(ctx, &mcp.CompleteParams{
			Argument: mcp.CompleteParamsArgument{Name: argName, Value: prefix},
			Ref:      &mcp.CompleteReference{Type: "ref/prompt", Name: "code_review"},
		})
		if err != nil {
			log.Fatalf("Complete: %v", err)
		}
		fmt.Printf("  Complete(%q, %q) → %v  hasMore=%v\n",
			argName, prefix, res.Completion.Values, res.Completion.HasMore)
	}

	fmt.Println("=== language completions ===")
	complete("language", "")   // all options
	complete("language", "py") // → [python]
	complete("language", "go") // → [go]
	complete("language", "r")  // → [rust]

	fmt.Println("\n=== focus_area completions ===")
	complete("focus_area", "")    // all options
	complete("focus_area", "sec") // → [security]
	complete("focus_area", "con") // → [concurrency]
}
