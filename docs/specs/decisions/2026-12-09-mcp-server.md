# MCP server (2026-12-09)

Answered design questions for the `mcp` service (Claude and ChatGPT connectors).

| Question | Decision |
|---|---|
| Transport | Stateless Streamable HTTP at `/mcp`: no server-side session, horizontally scalable. Env vars only. |
| Authentication | Both OAuth 2.1 with Keycloak as authorization server (RFC 9728 metadata, 401 challenge, audience-bound tokens, PKCE, dynamic client registration) and intranet API keys. Dev login tokens work in development. |
| Trust | The MCP server forwards the caller's token or API key to the gateway; authz, audit and rate limits apply unchanged. |
| Tool design | Hybrid and token-optimized: a few curated hot-path tools plus generic operations built from the services' OpenAPI specs (search, describe, read, call). Compact answers, small default pages, cursor passthrough, truncation hints. Full read/write; writes annotated destructive. |
| Step-up | Operations requiring a second factor are not callable: short error pointing to the web app; flagged in search results. |
| Hosting | Dedicated host (`hosts.mcp` in Helm), configurable through env vars. |

Implementation notes:

- `call_operation` is split into `read_operation` (GET, read-only annotation) and `call_operation` (writes,
  destructive annotation) because MCP annotations are per tool, not per call.
- Keycloak does not accept ChatGPT's Client ID Metadata Document, so DCR is the common registration path;
  audience binding uses an `mcp` client scope with an audience mapper (resource indicators are experimental).
