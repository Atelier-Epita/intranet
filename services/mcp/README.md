# mcp

Model Context Protocol server (port 8096) so that Claude, ChatGPT and other MCP clients can use the intranet.
Stateless Streamable HTTP at `/mcp` (MCP 2025-06-18 to 2026-07-28, JSON responses, no session), built on the
official Go SDK. Every tool call is a REST call to the gateway **with the caller's own credential**, so
authentication, authorization (authz), audit and rate limits apply unchanged. No database.

- **Auth**: OAuth 2.1 access tokens issued by Keycloak for this resource (`aud` = `MCP_AUDIENCE`, verified
  locally against the realm JWKS) or intranet API keys (validated by the gateway, positive cache
  `TOKEN_CACHE_TTL`). Unauthenticated calls get 401 with
  `WWW-Authenticate: Bearer resource_metadata=…, scope="mcp"`; the RFC 9728 metadata is served at
  `/.well-known/oauth-protected-resource` and `/.well-known/oauth-protected-resource/mcp`.
- **Tools**: `search`, `whoami`, `find_members`, `find_items`, `list_borrowings`, `list_events`, plus
  `search_operations`, `describe_operation`, `read_operation` (GET) and `call_operation` (writes) over every
  public operation of the services' OpenAPI specs (embedded copies in `internal/openapi/gen`, refreshed with
  `go generate ./...`; a test fails when they are stale).
- **Step-up**: operations needing a recent second factor are refused before any call, with a pointer to the
  web app; a 403 `step_up_required` from a service gives the same message.
- **Output**: compact JSON (empty values dropped, strings over 800 bytes trimmed), default page size
  `MCP_DEFAULT_LIMIT`, `next_cursor` passed through, answers cut at `MCP_MAX_RESULT_BYTES` with a hint.

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV`, `LOG_LEVEL`, `OTEL_EXPORTER_OTLP_ENDPOINT` | `production`, `info`, empty | Common settings |
| `HTTP_ADDR`, `METRICS_ADDR` | `:8096`, `:9196` | Listeners |
| `GATEWAY_URL` | `http://localhost:8080` | Internal gateway base URL |
| `MCP_RESOURCE_URL` | `http://localhost:8096/mcp` | Public URL of the endpoint (OAuth resource); its path is the local route |
| `OIDC_ISSUER_URL` | empty | Keycloak realm; enables OAuth tokens (required in production) |
| `MCP_AUDIENCE` | `MCP_RESOURCE_URL` | Required access token audience |
| `MCP_SCOPES` | `mcp` | Scopes advertised in the metadata and the 401 challenge |
| `MCP_ALLOWED_ORIGINS` | none | Browser origins accepted on `/mcp` (requests with another `Origin` get 403) |
| `TRUSTED_PROXIES` | none | CIDRs allowed to set `X-Forwarded-For` (the client IP is forwarded to the gateway) |
| `MCP_DEV_TOKENS` | `false` | Accept dev login session IDs as bearer tokens (development only) |
| `WEB_URL` | `http://localhost:3000` | Web app URL shown for web-only actions |
| `MCP_DOCS_URL` | empty | `resource_documentation` of the metadata |
| `UPSTREAM_TIMEOUT` | `30s` | Gateway call timeout |
| `TOKEN_CACHE_TTL` | `30s` | Cache of gateway-validated API keys (`0s` disables) |
| `MCP_MAX_RESULT_BYTES`, `MCP_DEFAULT_LIMIT` | `24000`, `10` | Output budget per call, default page size |

The gateway must accept the tokens: set its `OAUTH_AUDIENCES` to `MCP_RESOURCE_URL`, and add the MCP pods to
its `TRUSTED_PROXIES` so that API key IP allow-lists see the real client address.

## Tests

`go test ./...` (fake gateway and fake OIDC issuer, no container).
