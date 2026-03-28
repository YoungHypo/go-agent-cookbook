# Chapter 1: Hello MCP

The simplest possible MCP program. It creates a server and a client in the same
process, connects them with an **in-memory transport**, registers one tool, and
calls it.

This chapter establishes the mental model for all subsequent chapters:

```
Client  ──[in-memory transport]──  Server
   │                                  │
   │   CallTool("add", {a,b})         │
   │ ──────────────────────────────> │
   │                                  │  addToolHandler(...)
   │        CallToolResult            │
   │ <────────────────────────────── │
```

## Run

```bash
go run ./01-hello/
```

## Key APIs

| API | Description |
|-----|-------------|
| `mcp.NewServer(...)` | Create a server |
| `mcp.NewClient(...)` | Create a client |
| `mcp.NewInMemoryTransports()` | Create a paired in-process transport |
| `server.Connect(ctx, transport, nil)` | Start the server session |
| `client.Connect(ctx, transport, nil)` | Connect the client |
| `session.CallTool(ctx, params)` | Invoke a tool |
