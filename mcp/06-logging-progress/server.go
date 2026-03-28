package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerBatchProcessor(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "batch_data_processor",
		Description: "Process a batch of tasks, reporting log messages and progress after each one",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"task_count": {
					"type": "integer",
					"description": "Number of tasks to process (default: 5)",
					"minimum": 1,
					"maximum": 20
				}
			}
		}`),
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			TaskCount int `json:"task_count"`
		}
		_ = json.Unmarshal(req.Params.Arguments, &args)

		taskCount := args.TaskCount
		if taskCount == 0 {
			taskCount = 5
		}

		// The client may pass a progress token inside Meta so the server can
		// associate notifications with this specific call.
		progressToken := req.Params.GetProgressToken()

		for i := 1; i <= taskCount; i++ {
			time.Sleep(300 * time.Millisecond) // simulate work

			// Push a log message to the client.
			_ = req.Session.Log(ctx, &mcp.LoggingMessageParams{
				Level: "info",
				Data:  fmt.Sprintf("Processing task %d/%d", i, taskCount),
			})

			// Push a progress notification if the client provided a token.
			if progressToken != nil {
				_ = req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
					ProgressToken: progressToken,
					Progress:      float64(i),
					Total:         float64(taskCount),
				})
			}
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("All %d tasks completed.", taskCount)},
			},
		}, nil
	})
}
