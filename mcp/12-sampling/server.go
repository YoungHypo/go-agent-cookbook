package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerSmartScraperTool(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "smart_web_scraper",
		Description: "Fetch a web page and use the client's LLM to extract a concise summary",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"url": {"type": "string", "description": "URL to scrape"}
			},
			"required": ["url"]
		}`),
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, err
		}

		// Step 1: simulate fetching raw HTML.
		rawHTML := fmt.Sprintf(
			"<html>... lots of noise from %s ... key data: Q3 net income $30B ...</html>",
			args.URL,
		)

		// Step 2: ask the client's LLM to summarise the page (Sampling / CreateMessage).
		// This is a "reverse call": server → client → LLM.
		// Execution blocks here until the client returns the model's response.
		samplingRes, err := req.Session.CreateMessage(ctx, &mcp.CreateMessageParams{
			Messages: []*mcp.SamplingMessage{
				{
					Role: "user",
					Content: &mcp.TextContent{
						Text: "Extract only the key data from the following HTML, no filler:\n" + rawHTML,
					},
				},
			},
			MaxTokens: 100,
		})
		if err != nil {
			return nil, fmt.Errorf("sampling (CreateMessage) failed: %w", err)
		}

		// Step 3: use the LLM's response as the tool result.
		summary := "(no text response)"
		if tc, ok := samplingRes.Content.(*mcp.TextContent); ok {
			summary = tc.Text
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Summary: " + summary},
			},
		}, nil
	})
}
