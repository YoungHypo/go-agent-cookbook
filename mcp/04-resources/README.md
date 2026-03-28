# Chapter 4: Resources

Resources let a server expose data that clients can read. Unlike tools (which
execute actions), resources are read-only data endpoints identified by URIs.

There are two kinds:

| Kind | Example URI | Description |
|------|-------------|-------------|
| **Static resource** | `config://app/settings` | Fixed URI, same content every call |
| **Resource template** | `db://users/{user_id}/profile` | URI template — client fills in variables |

## Run

```bash
go run ./04-resources/
```

## Key APIs

| API | Description |
|-----|-------------|
| `server.AddResource(resource, handler)` | Register a static resource |
| `server.AddResourceTemplate(template, handler)` | Register a URI-template resource |
| `session.ListResources(ctx, nil)` | List static resources |
| `session.ListResourceTemplates(ctx, nil)` | List resource templates |
| `session.ReadResource(ctx, params)` | Fetch a resource by URI |
