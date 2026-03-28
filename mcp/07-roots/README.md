# Chapter 7: Roots

Roots let the **client** declare a set of allowed workspace directories.
A well-behaved server-side tool calls `ListRoots` before accessing the
filesystem and rejects any path that does not fall under one of those roots.

This provides a simple access-control layer:
- The client controls what the server may touch.
- The server enforces the boundary at the tool level.

## Flow

```
Client declares roots  →  Server tool calls ListRoots  →  Validates path  →  Allow / Deny
```

## Run

```bash
go run ./07-roots/
```

## Key APIs

| API | Description |
|-----|-------------|
| `client.AddRoots(roots...)` | Declare allowed roots on the client before connecting |
| `req.Session.ListRoots(ctx, nil)` | Fetch the client's roots from inside a tool handler |
| `root.URI` | Typically `file:///absolute/path` |
