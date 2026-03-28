# Chapter 12: Sampling

Sampling (also called `CreateMessage`) lets the **server call back into
the client's LLM** from inside a tool handler.

This reverses the usual direction: instead of the client asking the server,
the server asks the client's AI model to process something.

## Use cases

- Summarising large documents fetched by a tool
- Classifying or translating content inline
- Letting the server make AI-powered decisions without embedding its own model

## Flow

```
client  → CallTool("smart_web_scraper", {url})
                 ↓
server fetches raw HTML
                 ↓
server  → session.CreateMessage(ctx, {messages, maxTokens})   ← blocks
                 ↓
client  ← SamplingHandler fires  (call real LLM here)
                 ↓
LLM returns response
                 ↓
client  → CreateMessageResult{role, content, model}
                 ↓
server  ← CreateMessage() returns
                 ↓
server returns summarised result to client
```

## Security note

A malicious server could use `CreateMessage` to extract information or
manipulate the LLM. Clients should validate or constrain what the server
is allowed to ask the model.

## Run

```bash
go run ./12-sampling/
```

## Key APIs

| API | Description |
|-----|-------------|
| `ClientOptions.CreateMessageHandler` | Handle `CreateMessage` requests from the server |
| `req.Session.CreateMessage(ctx, params)` | Call the client's LLM from inside a tool |
| `params.Messages` | The conversation to send to the model |
| `params.MaxTokens` | Limit on the model's response length |
| `result.Content` | The model's reply (`*mcp.TextContent`) |
