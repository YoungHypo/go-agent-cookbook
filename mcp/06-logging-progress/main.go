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
		&mcp.Implementation{Name: "logging-progress-demo-server", Version: "1.0.0"},
		nil,
	)
	registerBatchProcessor(server)

	// ------------------------------------------
	// Client setup: register handlers for incoming
	// log messages and progress notifications.
	// ------------------------------------------
	client := mcp.NewClient(
		&mcp.Implementation{Name: "logging-progress-demo-client", Version: "1.0.0"},
		&mcp.ClientOptions{
			// LoggingMessageHandler is called each time the server sends a log event.
			LoggingMessageHandler: func(ctx context.Context, req *mcp.LoggingMessageRequest) {
				fmt.Printf("[log]  level=%-8s  %v\n", req.Params.Level, req.Params.Data)
			},
			// ProgressNotificationHandler is called each time the server reports progress.
			ProgressNotificationHandler: func(ctx context.Context, req *mcp.ProgressNotificationClientRequest) {
				token := req.Params.ProgressToken
				p := req.Params.Progress
				total := req.Params.Total
				bar := int(p / total * 20)
				fmt.Printf("[progress] token=%-12v  [%-20s] %.0f/%.0f\n",
					token, repeat("#", bar), p, total)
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

	// Tell the server we want log messages at "info" level and above.
	if err := clientSession.SetLoggingLevel(ctx, &mcp.SetLoggingLevelParams{Level: "info"}); err != nil {
		log.Fatalf("SetLoggingLevel: %v", err)
	}

	// ------------------------------------------
	// Call the long-running tool, passing a
	// progress token so we receive notifications.
	// ------------------------------------------
	fmt.Println("=== Calling batch_data_processor (task_count=5) ===")
	res, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "batch_data_processor",
		Arguments: map[string]any{"task_count": 5},
		Meta:      mcp.Meta{"progressToken": "job-001"},
	})
	if err != nil {
		log.Fatalf("CallTool: %v", err)
	}

	fmt.Printf("\n=== Final result ===\n%s\n", res.Content[0].(*mcp.TextContent).Text)
}

// repeat returns a string consisting of n copies of s.
func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
