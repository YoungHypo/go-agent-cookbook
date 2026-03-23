# MCP (Model Context Protocol) Go 语言用法完全指南

## 目录

1. [概述](#概述)
2. [快速开始](#快速开始)
3. [核心概念](#核心概念)
4. [完整通信流程](#完整通信流程)
5. [API 参考](#api-参考)
6. [常见问题](#常见问题)

---

## 概述

MCP (Model Context Protocol) 是一个用于在 LLM 和外部工具/资源之间进行通信的协议。本项目展示了如何使用 Go 语言实现 MCP Client 和 Server 之间的通信。

### 本文档涵盖内容

- MCP Server 和 Client 的创建
- 工具（Tool）的注册与调用
- 传输层（Transport）的配置
- 请求与响应的处理
- JSON Schema 参数定义

---

## 快速开始

### 安装依赖

```bash
go get github.com/modelcontextprotocol/go-sdk/mcp
```

### 完整示例

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"

    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
    ctx := context.Background()

    // 1. 创建 Server 和 Client
    server := mcp.NewServer(&mcp.Implementation{Name: "my-server", Version: "v1.0.0"}, nil)
    client := mcp.NewClient(&mcp.Implementation{Name: "my-client", Version: "v1.0.0"}, nil)

    // 2. 建立传输层连接
    t1, t2 := mcp.NewInMemoryTransports()
    serverSession, _ := server.Connect(ctx, t1, nil)
    clientSession, _ := client.Connect(ctx, t2, nil)

    // 3. 注册工具
    server.AddTool(addTool, addToolHandler)

    // 4. 调用工具
    res, _ := clientSession.CallTool(ctx, &mcp.CallToolParams{
        Name: "add",
        Arguments: map[string]any{"a": 10.5, "b": 20.2},
    })

    // 5. 处理响应
    fmt.Println(res.Content[0].(*mcp.TextContent).Text)
}
```

---

## 核心概念

### 1. Server 与 Client

MCP 采用 Client-Server 架构：

```
┌─────────────┐         ┌─────────────┐
│   Client    │◄───────►│   Server    │
│  (调用方)   │  Transport │  (服务提供方) │
└─────────────┘         └─────────────┘
```

#### 创建 Server

```go
server := mcp.NewServer(&mcp.Implementation{
    Name:    "my-math-server",
    Version: "v1.0.0",
}, nil)
```

#### 创建 Client

```go
client := mcp.NewClient(&mcp.Implementation{
    Name:    "my-test-client",
    Version: "v1.0.0",
}, nil)
```

### 2. 工具（Tool）

工具是 Server 向 Client 提供的能力单元。

#### 工具定义（Tool Definition）

```go
var addTool = &mcp.Tool{
    Name:        "add",                    // 工具唯一标识
    Description: "将两个数字相加",         // 工具描述（供 LLM 理解）
    InputSchema: json.RawMessage(`{        // 输入参数的 JSON Schema
        "type": "object",
        "properties": {
            "a": { "type": "number" },
            "b": { "type": "number" }
        },
        "required": ["a", "b"]
    }`),
}
```

#### 工具处理器（Handler）

```go
func addToolHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    // 1. 定义参数结构体
    var args struct {
        A float64 `json:"a"`
        B float64 `json:"b"`
    }

    // 2. 解析 JSON 参数
    if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
        return nil, err
    }

    // 3. 执行业务逻辑
    result := args.A + args.B

    // 4. 返回结果
    return &mcp.CallToolResult{
        Content: []mcp.Content{
            &mcp.TextContent{Text: fmt.Sprintf("%f + %f = %f", args.A, args.B, result)},
        },
    }, nil
}
```

#### 注册工具

```go
server.AddTool(addTool, addToolHandler)
```

### 3. 传输层（Transport）

传输层负责 Client 和 Server 之间的数据传输。

```go
// 创建内存传输层（适用于进程内通信）
t1, t2 := mcp.NewInMemoryTransports()
```

#### 建立连接

```go
// Server 端
serverSession, err := server.Connect(ctx, t1, nil)
defer serverSession.Close()

// Client 端
clientSession, err := client.Connect(ctx, t2, nil)
defer clientSession.Close()
```

### 4. 调用工具

#### 客户端组装参数

```go
callParams := &mcp.CallToolParams{
    Name: "add",
    Arguments: map[string]any{
        "a": 10.5,
        "b": 20.2,
    },
}
```

#### 发起调用

```go
res, err := clientSession.CallTool(ctx, callParams)
if err != nil {
    log.Fatalf("工具调用出错: %v", err)
}
```

#### 处理响应

```go
// 检查错误状态
if res.IsError {
    fmt.Println("服务端返回了错误状态！")
}

// 遍历内容并进行类型断言
for _, content := range res.Content {
    if textContent, ok := content.(*mcp.TextContent); ok {
        fmt.Printf("收到结果: %s\n", textContent.Text)
    }
}
```

---

## 完整通信流程

```mermaid
flowchart TB
    subgraph Client["Client 端"]
        A1["clientSession.CallTool(ctx, callParams)"]
        A2["组装 CallToolParams"]
        A3["JSON 序列化"]
        A4["通过 Transport t2 发送"]
    end

    subgraph Transport["Transport Layer"]
        T1["t1 ↔ t2 内存通道"]
    end

    subgraph Server["Server 端"]
        B1["接收请求"]
        B2["查找 Tool: 'add'"]
        B3["调用 addToolHandler()"]
        B4["执行加法运算"]
        B5["返回 CallToolResult"]
    end

    A1 --> A2 --> A3 --> A4
    A4 --> T1 --> B1 --> B2 --> B3 --> B4 --> B5
    B5 --> T1 --> C1["处理响应"]
```

### JSON-RPC 消息格式

#### Request (Client → Server)

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "add",
    "arguments": {
      "a": 10.5,
      "b": 20.2
    }
  }
}
```

#### Response (Server → Client)

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "10.500000 + 20.200000 = 30.700000"
      }
    ]
  }
}
```

---

## API 参考

### 类型与结构体

| 类型 | 说明 |
|------|------|
| `mcp.Implementation{}` | Server/Client 元数据（Name, Version） |
| `mcp.Tool{}` | 工具定义（Name, Description, InputSchema） |
| `mcp.CallToolRequest` | 工具调用请求 |
| `mcp.CallToolParams` | 调用参数（Name, Arguments） |
| `mcp.CallToolResult` | 调用结果（Content, IsError） |
| `mcp.Content` | 内容接口 |
| `mcp.TextContent` | 文本内容实现 |

### 核心函数

| 函数 | 说明 |
|------|------|
| `mcp.NewServer()` | 创建 MCP 服务器 |
| `mcp.NewClient()` | 创建 MCP 客户端 |
| `mcp.NewInMemoryTransports()` | 创建内存传输层 |
| `server.AddTool()` | 注册工具 |
| `session.Connect()` | 建立连接 |
| `session.CallTool()` | 调用远程工具 |
| `session.Close()` | 关闭会话 |

### 回调函数签名

```go
func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error)
```

---

## 常见问题

### Q1: 为什么 InputSchema 用 json.RawMessage？

`json.RawMessage` 是延迟解析的原始 JSON 字节，避免提前解析开销，SDK 会根据需要自行解析。

```go
InputSchema: json.RawMessage(`{"type": "object", ...}`)
```

### Q2: 为什么参数需要手动解析？

`req.Params.Arguments` 是 `json.RawMessage` 类型，SDK 不会自动转换为 Go 结构体，需要手动调用 `json.Unmarshal`。

### Q3: Content 为什么是切片？

MCP 支持返回多种类型的内容（文本、图片、资源等），因此使用 `[]mcp.Content` 切片。

### Q4: 如何处理错误？

```go
// 在 handler 中返回错误
if err != nil {
    return nil, err
}

// 在调用方检查 IsError 标志
if res.IsError {
    fmt.Println("服务端返回错误")
}
```

---
