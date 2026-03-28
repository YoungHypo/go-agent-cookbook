# Chapter 9: Annotations

Annotations are metadata attached to a `Tool` that tell clients and AI agents
how to handle the tool safely — without having to call it first.

## The four hints

| Hint | Type | Default | Meaning |
|------|------|---------|---------|
| `ReadOnlyHint` | `bool` | `false` | Tool makes no side effects |
| `DestructiveHint` | `*bool` | `nil` | Operation is irreversible — agent should confirm |
| `IdempotentHint` | `bool` | `false` | Calling multiple times is safe (retry-friendly) |
| `OpenWorldHint` | `*bool` | `nil` | Tool accesses external services (network, email, etc.) |

Pointer types (`*bool`) allow a three-state value: `true`, `false`, or
unset (`nil` = unknown / not declared).

## How agents use annotations

```
ReadOnlyHint=true      → call without user confirmation
DestructiveHint=true   → show a confirmation dialog before calling
IdempotentHint=true    → safe to retry on failure
OpenWorldHint=true     → warn user that external network access will occur
```

## Run

```bash
go run ./09-annotations/
```

## Key API

| API | Description |
|-----|-------------|
| `tool.Annotations` | `*mcp.ToolAnnotations` field on the tool definition |
| `listResult.Tools[i].Annotations` | Read annotations returned by ListTools |
