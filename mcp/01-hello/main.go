package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// addTool is the definition (metadata) for the "add" tool.
var addTool = &mcp.Tool{
	Name:        "add",
	Description: "Add two numbers together",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"a": { "type": "number" },
			"b": { "type": "number" }
		},
		"required": ["a", "b"]
	}`),
}

// addToolHandler is called when the "add" tool is invoked.
func addToolHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		A float64 `json:"a"`
		B float64 `json:"b"`
	}

	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	result := args.A + args.B
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("%g + %g = %g", args.A, args.B, result)},
		},
	}, nil
}

func main() {
	ctx := context.Background()

	// ------------------------------------------
	// 1. Create the MCP Server
	// ------------------------------------------
	server := mcp.NewServer(&mcp.Implementation{Name: "hello-server", Version: "1.0.0"}, nil)
	server.AddTool(addTool, addToolHandler)

	// ------------------------------------------
	// 2. Create the MCP Client
	// ------------------------------------------
	client := mcp.NewClient(&mcp.Implementation{Name: "hello-client", Version: "1.0.0"}, nil)

	// ------------------------------------------
	// 3. Connect via in-memory transport
	//    t1 and t2 are two ends of the same pipe.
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
	// 4. Call the tool from the client
	// ------------------------------------------
	fmt.Println(">>> Calling 'add' tool...")

	res, err := clientSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "add",
		Arguments: map[string]any{"a": 10.5, "b": 20.2},
	})
	if err != nil {
		log.Fatalf("CallTool: %v", err)
	}

	// ------------------------------------------
	// 5. Print the result
	// ------------------------------------------
	for _, content := range res.Content {
		if tc, ok := content.(*mcp.TextContent); ok {
			fmt.Printf("<<< Result: %s\n", tc.Text)
		}
	}
}
