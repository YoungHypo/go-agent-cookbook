package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// cpuUsage holds the current simulated CPU usage percentage.
var cpuUsage float64 = 30.0

// setupCPUMetric registers a subscribable resource and starts a background
// goroutine that updates cpuUsage every second and notifies subscribers.
func setupCPUMetric(server *mcp.Server) {
	server.AddResource(&mcp.Resource{
		URI:         "metrics://cpu/usage",
		Name:        "CPU Usage",
		Description: "Real-time CPU usage percentage; supports change subscriptions",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		text := fmt.Sprintf(
			`{"metric":"cpu_usage","value":%.1f,"unit":"%%","timestamp":"%s"}`,
			cpuUsage, time.Now().Format(time.RFC3339),
		)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: req.Params.URI, Text: text},
			},
		}, nil
	})

	// Background goroutine: mutate cpuUsage and notify all subscribers.
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			delta := (rand.Float64() - 0.5) * 20
			cpuUsage += delta
			if cpuUsage < 5 {
				cpuUsage = 5
			}
			if cpuUsage > 95 {
				cpuUsage = 95
			}

			// ResourceUpdated tells the SDK to push a notification to every
			// client that has subscribed to this URI.
			_ = server.ResourceUpdated(context.Background(), &mcp.ResourceUpdatedNotificationParams{
				URI: "metrics://cpu/usage",
			})
		}
	}()
}
