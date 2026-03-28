package main

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var languageOptions = []string{
	"go", "python", "rust", "javascript", "typescript",
	"java", "kotlin", "swift", "cpp", "csharp",
}

var focusAreaOptions = []string{
	"security", "performance", "readability",
	"testing", "error_handling", "concurrency",
}

// registerCompletablePrompt registers a prompt whose arguments support
// server-side auto-completion.
func registerCompletablePrompt(server *mcp.Server) {
	server.AddPrompt(&mcp.Prompt{
		Name:        "code_review",
		Description: "Initialize an expert code-reviewer persona for a specific language",
		Arguments: []*mcp.PromptArgument{
			{Name: "language", Description: "Programming language (supports completion)", Required: true},
			{Name: "focus_area", Description: "Review focus (supports completion)", Required: false},
		},
	}, func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		language := req.Params.Arguments["language"]
		focusArea := req.Params.Arguments["focus_area"]
		if focusArea == "" {
			focusArea = "general best practices"
		}

		return &mcp.GetPromptResult{
			Description: "code review expert",
			Messages: []*mcp.PromptMessage{
				{
					Role: "user",
					Content: &mcp.TextContent{
						Text: "Act as a senior " + language + " expert. Review code focusing on " + focusArea + ".",
					},
				},
			},
		}, nil
	})
}

// buildCompletionHandler returns a handler that filters language and
// focus_area options by the prefix the user has typed so far.
func buildCompletionHandler() func(context.Context, *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	return func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
		name := req.Params.Argument.Name
		prefix := strings.ToLower(req.Params.Argument.Value)

		var pool []string
		switch name {
		case "language":
			pool = languageOptions
		case "focus_area":
			pool = focusAreaOptions
		}

		var matches []string
		for _, opt := range pool {
			if strings.HasPrefix(opt, prefix) {
				matches = append(matches, opt)
			}
		}

		return &mcp.CompleteResult{
			Completion: mcp.CompletionResultDetails{
				Values:  matches,
				HasMore: false,
			},
		}, nil
	}
}
