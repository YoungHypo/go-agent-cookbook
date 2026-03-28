# Chapter 3: Tools

Tools are the primary way MCP servers expose callable functionality to clients
and AI agents. A tool has a name, a description, and a JSON Schema that
describes its input parameters.

## Concepts

- **Tool definition** (`*mcp.Tool`): metadata — name, description, JSON Schema.
- **Tool handler**: the Go function that executes when the tool is called.
- **`IsError`**: when `true`, the result contains an error message instead of a
  normal result. The client treats this as a tool-level error, not a protocol error.

## Run

```bash
go run ./03-tools/
```

## Key APIs

| API | Description |
|-----|-------------|
| `server.AddTool(tool, handler)` | Register a tool on the server |
| `session.ListTools(ctx, nil)` | List all available tools |
| `session.CallTool(ctx, params)` | Call a tool by name |
| `result.IsError` | `true` when the tool itself reports an error |
