# mcp

Model Context Protocol server (port 8096) for Claude, ChatGPT and other assistants. Documentation and env vars:
[`docs/site/docs/dev/services/mcp.md`](../../docs/site/docs/dev/services/mcp.md).

```sh
go generate ./...   # refresh the embedded OpenAPI files after an API change
go test ./...       # no container needed
```
