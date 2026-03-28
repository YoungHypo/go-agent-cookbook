package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	// ------------------------------------------
	// Server setup: enable subscribe / unsubscribe
	// ------------------------------------------
	server := mcp.NewServer(
		&mcp.Implementation{Name: "subscriptions-demo-server", Version: "1.0.0"},
		&mcp.ServerOptions{
			SubscribeHandler: func(ctx context.Context, req *mcp.SubscribeRequest) error {
				fmt.Printf("[server] subscription added   uri=%s\n", req.Params.URI)
				return nil
			},
			UnsubscribeHandler: func(ctx context.Context, req *mcp.UnsubscribeRequest) error {
				fmt.Printf("[server] subscription removed uri=%s\n", req.Params.URI)
				return nil
			},
		},
	)
	setupCPUMetric(server)

	// ------------------------------------------
	// Client setup: handle resource update events
	// ------------------------------------------
	updateCount := 0
	client := mcp.NewClient(
		&mcp.Implementation{Name: "subscriptions-demo-client", Version: "1.0.0"},
		&mcp.ClientOptions{
			// ResourceUpdatedHandler fires whenever the server calls ResourceUpdated
			// for a URI this client has subscribed to.
			ResourceUpdatedHandler: func(ctx context.Context, req *mcp.ResourceUpdatedNotificationRequest) {
				updateCount++
				fmt.Printf("[client] update #%d received  uri=%s\n", updateCount, req.Params.URI)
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
	// Step 1: one-off read before subscribing
	// ------------------------------------------
	fmt.Println("=== Step 1: read resource (no subscription yet) ===")
	res, err := clientSession.ReadResource(ctx, &mcp.ReadResourceParams{URI: "metrics://cpu/usage"})
	if err != nil {
		log.Fatalf("ReadResource: %v", err)
	}
	fmt.Printf("  initial value: %s\n", res.Contents[0].Text)

	// ------------------------------------------
	// Step 2: subscribe and wait for notifications
	// ------------------------------------------
	fmt.Println("\n=== Step 2: subscribe — waiting 4 seconds for updates ===")
	if err := clientSession.Subscribe(ctx, &mcp.SubscribeParams{URI: "metrics://cpu/usage"}); err != nil {
		log.Fatalf("Subscribe: %v", err)
	}

	time.Sleep(4 * time.Second)

	// ------------------------------------------
	// Step 3: unsubscribe and verify silence
	// ------------------------------------------
	fmt.Println("\n=== Step 3: unsubscribe ===")
	if err := clientSession.Unsubscribe(ctx, &mcp.UnsubscribeParams{URI: "metrics://cpu/usage"}); err != nil {
		log.Fatalf("Unsubscribe: %v", err)
	}

	beforeCount := updateCount
	fmt.Println("[client] waiting 2 more seconds to verify no further updates...")
	time.Sleep(2 * time.Second)

	if updateCount == beforeCount {
		fmt.Println("[client] confirmed: no updates received after unsubscribe")
	} else {
		fmt.Printf("[client] unexpected: %d update(s) received after unsubscribe\n", updateCount-beforeCount)
	}

	fmt.Printf("\n=== Done. Total updates received: %d ===\n", updateCount)
}
