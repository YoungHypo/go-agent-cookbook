package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ==========================================
// 工具定义
// ==========================================

// addTool 是 "add" 工具的定义（元数据）
var addTool = &mcp.Tool{
	Name:        "add",
	Description: "将两个数字相加",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"a": { "type": "number" },
			"b": { "type": "number" }
		},
		"required": ["a", "b"]
	}`),
}

// addToolHandler 是 "add" 工具被调用时的处理函数
func addToolHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 定义参数结构体
	var args struct {
		A float64 `json:"a"`
		B float64 `json:"b"`
	}

	// 解析 JSON 参数
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	// 执行加法运算
	result := args.A + args.B
	resultText := fmt.Sprintf("%f + %f = %f", args.A, args.B, result)

	// 返回 TextContent 结果
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: resultText},
		},
	}, nil
}

// ==========================================
// main 函数
// ==========================================

func main() {
	ctx := context.Background()

	// ==========================================
	// 1. 构建 MCP Server（服务端）
	// ==========================================
	server := mcp.NewServer(&mcp.Implementation{Name: "my-math-server", Version: "v1.0.0"}, nil)

	// 注册 "add" 工具，传入工具定义和处理函数
	server.AddTool(addTool, addToolHandler)

	// ==========================================
	// 2. 构建 MCP Client（客户端）
	// ==========================================
	client := mcp.NewClient(&mcp.Implementation{Name: "my-test-client", Version: "v1.0.0"}, nil)

	// ==========================================
	// 3. 配置 Transport 层并建立连接
	// ==========================================
	// 使用基于内存的传输层，这对 (t1, t2) 相当于两根网线的两端
	t1, t2 := mcp.NewInMemoryTransports()

	// 启动 Server 监听
	serverSession, err := server.Connect(ctx, t1, nil)
	if err != nil {
		log.Fatalf("Server 连接失败: %v", err)
	}
	defer serverSession.Close()

	// 启动 Client 连接
	clientSession, err := client.Connect(ctx, t2, nil)
	if err != nil {
		log.Fatalf("Client 连接失败: %v", err)
	}
	defer clientSession.Close()

	// ==========================================
	// 4. 客户端发起工具调用测试
	// ==========================================
	fmt.Println(">>> 客户端正在调用 'add' 工具...")

	// 组装调用参数
	callParams := &mcp.CallToolParams{
		Name: "add",
		Arguments: map[string]any{
			"a": 10.5,
			"b": 20.2,
		},
	}

	// 客户端调用工具并等待返回
	res, err := clientSession.CallTool(ctx, callParams)
	if err != nil {
		log.Fatalf("工具调用出错: %v", err)
	}

	// ==========================================
	// 5. 解析并打印服务端返回的结果
	// ==========================================
	if res.IsError {
		fmt.Println("服务端返回了错误状态！")
	}

	for _, content := range res.Content {
		// 断言判断返回内容的类型
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Printf("<<< 收到结果: %s\n", textContent.Text)
		}
	}
}
