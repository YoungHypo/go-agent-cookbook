package shared

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ==========================================
// Math Tools
// ==========================================

// AddTool is the definition for the "add" tool.
var AddTool = &mcp.Tool{
	Name:        "add",
	Description: "Add two numbers together, accepts parameters a and b, returns their sum",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"a": {
				"type": "number",
				"description": "The first number"
			},
			"b": {
				"type": "number",
				"description": "The second number"
			}
		},
		"required": ["a", "b"]
	}`),
}

// AddToolHandler handles invocations of the "add" tool.
func AddToolHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		A float64 `json:"a"`
		B float64 `json:"b"`
	}

	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("Parameter parsing error: %v", err)},
			},
			IsError: true,
		}, nil
	}

	result := args.A + args.B
	resultText := fmt.Sprintf("%.2f + %.2f = %.2f", args.A, args.B, result)
	log.Printf("[add] %.2f + %.2f = %.2f", args.A, args.B, result)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: resultText},
		},
	}, nil
}

// SubtractTool is the definition for the "subtract" tool.
var SubtractTool = &mcp.Tool{
	Name:        "subtract",
	Description: "Subtract two numbers, accepts parameters a and b, returns a - b",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"a": {
				"type": "number",
				"description": "The minuend"
			},
			"b": {
				"type": "number",
				"description": "The subtrahend"
			}
		},
		"required": ["a", "b"]
	}`),
}

// SubtractToolHandler handles invocations of the "subtract" tool.
func SubtractToolHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		A float64 `json:"a"`
		B float64 `json:"b"`
	}

	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("Parameter parsing error: %v", err)},
			},
			IsError: true,
		}, nil
	}

	result := args.A - args.B
	resultText := fmt.Sprintf("%.2f - %.2f = %.2f", args.A, args.B, result)
	log.Printf("[subtract] %.2f - %.2f = %.2f", args.A, args.B, result)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: resultText},
		},
	}, nil
}

// ==========================================
// File Tools
// ==========================================

// ReadLogTool is the definition for the "read_log" tool.
var ReadLogTool = &mcp.Tool{
	Name:        "read_log",
	Description: "Read the contents of a specified log file",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"filename": { "type": "string", "description": "Path to the file to read" },
			"maxLines": { "type": "integer", "minimum": 1, "maximum": 1000, "description": "Maximum number of lines to read (default: 100)" }
		},
		"required": ["filename"]
	}`),
}

// ReadLogToolHandler handles invocations of the "read_log" tool.
func ReadLogToolHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Filename string `json:"filename"`
		MaxLines int    `json:"maxLines"`
	}

	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, fmt.Errorf("schema validation failed: %w", err)
	}

	if args.MaxLines == 0 {
		args.MaxLines = 100
	}

	file, err := os.Open(args.Filename)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("Cannot open file %s: %v", args.Filename, err)},
			},
			IsError: true,
		}, nil
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for i := 0; i < args.MaxLines && scanner.Scan(); i++ {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("Error reading file %s: %v", args.Filename, err)},
			},
			IsError: true,
		}, nil
	}

	content := ""
	for i, line := range lines {
		if i > 0 {
			content += "\n"
		}
		content += line
	}

	resultText := fmt.Sprintf("Read %d lines from %s:\n%s", len(lines), args.Filename, content)
	log.Printf("[read_log] file: %s, lines: %d", args.Filename, len(lines))

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: resultText},
		},
	}, nil
}
