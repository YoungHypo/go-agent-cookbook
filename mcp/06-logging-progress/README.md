# Chapter 6: Logging & Progress

Long-running tools can push real-time updates to the client without waiting
for the tool to return. MCP provides two dedicated channels for this:

| Channel | Direction | Purpose |
|---------|-----------|---------|
| **Log messages** | server → client | Structured log events (debug / info / warning / error) |
| **Progress notifications** | server → client | Numeric progress tied to a `progressToken` |

## How it works

1. The client registers handlers in `ClientOptions` before connecting.
2. The client calls `SetLoggingLevel` to subscribe to log messages at a given level.
3. When calling a tool, the client attaches a `progressToken` in `Meta`.
4. The server calls `req.Session.Log(...)` and `req.Session.NotifyProgress(...)` inside the handler.
5. The SDK dispatches these notifications to the client's handlers asynchronously.

## Run

```bash
go run ./06-logging-progress/
```

## Key APIs

| API | Description |
|-----|-------------|
| `ClientOptions.LoggingMessageHandler` | Called when the server sends a log event |
| `ClientOptions.ProgressNotificationHandler` | Called when the server sends progress |
| `session.SetLoggingLevel(ctx, params)` | Subscribe to log messages at a minimum level |
| `req.Session.Log(ctx, params)` | Send a log message from inside a tool handler |
| `req.Session.NotifyProgress(ctx, params)` | Send a progress update from inside a tool handler |
| `req.Params.GetProgressToken()` | Extract the progress token the client passed in Meta |
