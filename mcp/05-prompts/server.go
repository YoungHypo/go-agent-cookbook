package main

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerPrompts(server *mcp.Server) {
	server.AddPrompt(&mcp.Prompt{
		Name:        "expert_code_reviewer",
		Description: "Initialize an expert code reviewer persona for a specific programming language",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "language",
				Description: "The programming language to review (e.g. go, python, rust)",
				Required:    true,
			},
			{
				Name:        "focus_area",
				Description: "The review focus (e.g. security, performance, readability)",
				Required:    false,
			},
		},
	}, func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		args := req.Params.Arguments

		language := args["language"]
		if language == "" {
			return nil, fmt.Errorf("missing required argument: language")
		}

		focusArea := args["focus_area"]
		if focusArea == "" {
			focusArea = "general best practices"
		}

		// Build the system instruction that primes the LLM with the expert persona.
		systemPrompt := fmt.Sprintf(
			"You are a senior %s architect with 20 years of experience. "+
				"Review code with a focus on [%s]. "+
				"Be thorough and constructive.",
			language, focusArea,
		)

		assistantAck := fmt.Sprintf(
			"Understood. I am ready to review %s code with a focus on %s. "+
				"Please paste the code you want me to review.",
			language, focusArea,
		)

		return &mcp.GetPromptResult{
			Description: fmt.Sprintf("%s code reviewer initialized", language),
			Messages: []*mcp.PromptMessage{
				{
					Role:    "user",
					Content: &mcp.TextContent{Text: systemPrompt},
				},
				{
					Role:    "assistant",
					Content: &mcp.TextContent{Text: assistantAck},
				},
			},
		}, nil
	})
}
