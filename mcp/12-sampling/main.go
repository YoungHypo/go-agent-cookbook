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
		&mcp.Implementation{Name: "sampling-demo-server", Version: "1.0.0"},
		nil,
	)
	registerSmartScraperTool(server)

	// ------------------------------------------
	// Client setup: the SamplingHandler stands in
	// for a real LLM. In a production client this
	// would forward the request to the model API.
	// ------------------------------------------
	client := mcp.NewClient(
		&mcp.Implementation{Name: "sampling-demo-client", Version: "1.0.0"},
		&mcp.ClientOptions{
			// CreateMessageHandler is called when the server invokes CreateMessage.
			// A real implementation would call claude / openai / etc. here.
			CreateMessageHandler: func(ctx context.Context, req *mcp.CreateMessageRequest) (*mcp.CreateMessageResult, error) {
				fmt.Println("[client] SamplingHandler invoked by server")
				for i, msg := range req.Params.Messages {
					if tc, ok := msg.Content.(*mcp.TextContent); ok {
						fmt.Printf("[client]   message[%d] role=%s text=%.80s...\n",
							i, msg.Role, tc.Text)
					}
				}

				// Simulate a model response.
				simulatedReply := "Key data: Q3 net income $30B"

				fmt.Printf("[client] returning simulated LLM response: %q\n", simulatedReply)

				return &mcp.CreateMessageResult{
					Role:    "assistant",
					Content: &mcp.TextContent{Text: simulatedReply},
					Model:   "simulated-model-v1",
				}, nil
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

	// ------------------------------------------
	// Call the tool — the server will reach back
	// through the client to query the LLM.
	// ------------------------------------------
	fmt.Println("=== Calling smart_web_scraper ===")
	res, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "smart_web_scraper",
		Arguments: map[string]any{"url": "https://example.com/earnings"},
	})
	if err != nil {
		log.Fatalf("CallTool: %v", err)
	}

	fmt.Println("\n=== Tool result ===")
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			fmt.Println(tc.Text)
		}
	}
}
