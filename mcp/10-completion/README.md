# Chapter 10: Completion

Completion lets the server provide autocomplete suggestions for prompt
argument values as the user types — similar to IDE code completion.

## Flow

```
User types "py" into the "language" field
      ↓
Client sends Complete(ref=code_review, argument={name:language, value:"py"})
      ↓
Server CompletionHandler filters options with prefix "py"
      ↓
Returns ["python"]
```

## Key details

- Completion is attached to **prompts** (via `ref/prompt`) or **resources** (via `ref/resource`).
- The handler receives the argument **name** and the **partial value** typed so far.
- `HasMore: true` signals the client that there are more results available (pagination).

## Run

```bash
go run ./10-completion/
```

## Key APIs

| API | Description |
|-----|-------------|
| `ServerOptions.CompletionHandler` | Handle `Complete` requests |
| `req.Params.Argument.Name` | Which argument the user is filling in |
| `req.Params.Argument.Value` | The prefix typed so far |
| `session.Complete(ctx, params)` | Request completions from the server |
