# Chapter 2: Transports

MCP is transport-agnostic. The same protocol runs over different connection
mechanisms. This chapter shows the two most common transports used in production.

## Stdio Transport

The server runs as a **subprocess**. The client spawns it and communicates
through the process's stdin/stdout pipes. This is how Claude Desktop, Cursor,
and VS Code extensions connect to local MCP servers.

```
Client process
  │  spawns
  ▼
Server subprocess
  │  stdin  ◄── client writes JSON-RPC requests
  │  stdout ──► client reads JSON-RPC responses
```

### Run

```bash
# Terminal 1 (or let the client build it automatically):
go build -o /tmp/mcp-stdio-server ./02-transports/stdio/server/

# Terminal 1:
go run ./02-transports/stdio/client/
```

---

## SSE Transport (Server-Sent Events)

The server runs as a standalone **HTTP service**. The client opens a long-lived
SSE stream to receive server-to-client messages and sends requests via HTTP POST.
This is used when the MCP server needs to be accessed remotely or by multiple clients.

```
Client  ──POST /sse?sessionid=..──►  HTTP Server :8080
Client  ◄──── SSE event stream ────  HTTP Server :8080
```

The SSE server in this chapter also demonstrates the **factory pattern**: each
connecting client gets its own `*mcp.Server` instance, enabling per-user state
isolation while sharing a common database.

### Run

```bash
# Terminal 1 - start the server:
go run ./02-transports/sse/server/

# Terminal 2 - run the client:
go run ./02-transports/sse/client/
```

---

## Transport Comparison

| | Stdio | SSE |
|---|---|---|
| Server location | Local subprocess | Local or remote HTTP service |
| Connection | Process pipes (stdin/stdout) | HTTP long-poll |
| Multi-client | One client per process | Multiple clients per server |
| Typical use | IDE/agent integrations | Remote or shared servers |
| SDK type | `mcp.CommandTransport` (client) / `mcp.StdioTransport` (server) | `mcp.SSEClientTransport` (client) / `mcp.NewSSEHandler` (server) |
