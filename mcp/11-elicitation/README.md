# Chapter 11: Elicitation

Elicitation lets a server **pause a tool execution** and ask the client to
collect structured input from the user before continuing.

This is the MCP equivalent of a mid-flow confirmation dialog or form.

## Flow

```
client  → CallTool("deploy_service", {...})
                 ↓
server tool starts
                 ↓
server  → session.Elicit(ctx, {message, schema})   ← execution pauses here
                 ↓
client  ← ElicitationHandler fires (show form to user)
                 ↓
user fills form / clicks Accept | Decline | Cancel
                 ↓
client  → ElicitResult{action, content}
                 ↓
server  ← Elicit() returns with the user's response
                 ↓
server tool continues (validates input, proceeds or aborts)
                 ↓
client  ← CallToolResult
```

## Three user actions

| Action | Meaning |
|--------|---------|
| `"accept"` | User submitted the form; `Content` holds the field values |
| `"decline"` | User explicitly rejected the operation |
| `"cancel"` | User closed the dialog without deciding |

## Run

```bash
go run ./11-elicitation/
```

## Key APIs

| API | Description |
|-----|-------------|
| `ClientOptions.ElicitationHandler` | Handle incoming elicit requests from the server |
| `req.Session.Elicit(ctx, params)` | Pause a tool and request user input |
| `params.Message` | Instructions shown to the user |
| `params.RequestedSchema` | JSON Schema describing the form fields |
| `result.Action` | `"accept"`, `"decline"`, or `"cancel"` |
| `result.Content` | `map[string]any` of user-supplied field values |
