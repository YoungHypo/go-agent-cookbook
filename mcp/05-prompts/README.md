# Chapter 5: Prompts

Prompts are reusable, parameterized message templates stored on the server.
They let the server provide curated LLM instructions that clients can fetch
and inject into a conversation.

A prompt:
- Has a **name** and **description**
- Declares typed **arguments** (required or optional)
- Returns a list of `PromptMessage` objects (role + content) ready to send to an LLM

## Difference from Tools

| | Tools | Prompts |
|---|---|---|
| Purpose | Execute actions, return data | Prime an LLM with instructions |
| Invocation | `CallTool` | `GetPrompt` |
| Return | `CallToolResult` (text, data) | `GetPromptResult` (messages) |

## Run

```bash
go run ./05-prompts/
```

## Key APIs

| API | Description |
|-----|-------------|
| `server.AddPrompt(prompt, handler)` | Register a prompt template |
| `session.ListPrompts(ctx, nil)` | List all prompts and their arguments |
| `session.GetPrompt(ctx, params)` | Fetch a rendered prompt with arguments |
