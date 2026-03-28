# Go Agent Cookbook

A hands-on, chapter-by-chapter guide to building AI agents in Go.
Each chapter is a self-contained, runnable program. Read and run them in order
within each part.

## Parts

| Part | Directory | Protocol / Pattern | Status |
|------|-----------|--------------------|--------|
| I | [`mcp/`](mcp/) | Model Context Protocol | ✅ Complete |
| II | [`a2a/`](a2a/) | Agent-to-Agent Protocol (Google) | 🚧 Coming soon |
| III | [`react/`](react/) | ReAct (Reasoning + Acting) | 🚧 Coming soon |
| IV | [`patterns/`](patterns/) | Agent design patterns | 🚧 Coming soon |

---

## Part I — MCP (Model Context Protocol)

[`mcp/`](mcp/) is a complete walkthrough of the
[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

| # | Directory | Topic |
|---|-----------|-------|
| 1 | [`mcp/01-hello/`](mcp/01-hello/) | Minimal client–server with in-memory transport |
| 2 | [`mcp/02-transports/`](mcp/02-transports/) | Stdio (agent/IDE) and SSE/HTTP (remote server) transports |
| 3 | [`mcp/03-tools/`](mcp/03-tools/) | Defining and calling tools with JSON Schema |
| 4 | [`mcp/04-resources/`](mcp/04-resources/) | Static resources and URI-template resources |
| 5 | [`mcp/05-prompts/`](mcp/05-prompts/) | Parameterised prompt templates |
| 6 | [`mcp/06-logging-progress/`](mcp/06-logging-progress/) | Real-time log and progress notifications |
| 7 | [`mcp/07-roots/`](mcp/07-roots/) | Workspace boundary enforcement |
| 8 | [`mcp/08-subscriptions/`](mcp/08-subscriptions/) | Push notifications on resource changes |
| 9 | [`mcp/09-annotations/`](mcp/09-annotations/) | Tool safety hints (ReadOnly, Destructive, …) |
| 10 | [`mcp/10-completion/`](mcp/10-completion/) | Server-side autocomplete for prompt arguments |
| 11 | [`mcp/11-elicitation/`](mcp/11-elicitation/) | Pausing a tool to collect user input |
| 12 | [`mcp/12-sampling/`](mcp/12-sampling/) | Server calling back into the client's LLM |

### Shared utilities

[`mcp/shared/`](mcp/shared/) contains reusable tool definitions (`add`,
`subtract`, `read_log`) used by chapters 02 and 03.

### Running a chapter

```bash
go run ./mcp/01-hello/
go run ./mcp/03-tools/
go run ./mcp/06-logging-progress/
```

For chapters with multiple binaries (e.g. 02-transports), see the chapter's
own README.

---

## Prerequisites

- Go 1.22+
- Dependencies are already listed in `go.mod`

```bash
go mod download
```
