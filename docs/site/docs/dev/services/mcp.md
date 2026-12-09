---
title: mcp
description: Model Context Protocol server for Claude, ChatGPT and other AI assistants.
---

# mcp

**Role**: lets MCP clients (Claude, ChatGPT, Claude Code, VS Code…) use the intranet on behalf of a member.
It serves the [MCP](https://modelcontextprotocol.io/specification/2026-07-28) Streamable HTTP transport in
**stateless** mode at `/mcp` (protocol 2025-06-18 to 2026-07-28, JSON responses, no `Mcp-Session-Id`), so it
scales horizontally like every other service. Public host: `mcp.atelier-maker.fr` (`hosts.mcp` in Helm).

**Limits**: no database and no business logic. It never decides anything about identity or permissions:
every tool call is a REST call to the gateway **with the caller's own token or API key**, so authentication,
authz, audit and rate limits are exactly those of the REST API. Operations that need a step-up (finance,
bank, ID documents, member exports, second factors) and file uploads are web-app only.

## Authentication

| Credential | Accepted when | Validated by |
|---|---|---|
| OAuth 2.1 access token (Keycloak) | `aud` contains `MCP_AUDIENCE` (the resource URL) | the MCP server (JWKS, issuer, expiry) **and** the gateway (`OAUTH_AUDIENCES`) |
| API key `atl_<prefix>_<secret>` | always | the gateway (probe `GET /v1/authz/me/permissions`, cached `TOKEN_CACHE_TTL`) |
| Dev session ID | `MCP_DEV_TOKENS=true` (development) and gateway dev login | the gateway |

Discovery follows the MCP authorization spec: an unauthenticated request gets
`401` + `WWW-Authenticate: Bearer resource_metadata="https://mcp…/.well-known/oauth-protected-resource/mcp", scope="mcp"`;
the [RFC 9728](https://www.rfc-editor.org/rfc/rfc9728) document names the Keycloak realm as authorization
server; clients then use the realm metadata, register (Dynamic Client Registration) and run the authorization
code flow with PKCE (S256). Tokens are forwarded to the gateway, which accepts them only for the configured
audiences and never with a step-up ACR.

```mermaid
sequenceDiagram
  participant C as Claude / ChatGPT
  participant M as mcp
  participant K as Keycloak
  participant G as gateway
  C->>M: POST /mcp (no token)
  M-->>C: 401 resource_metadata
  C->>M: GET /.well-known/oauth-protected-resource/mcp
  C->>K: register (DCR), authorize (PKCE, scope mcp), token
  C->>M: POST /mcp, Bearer token
  M->>M: verify iss, aud, exp (JWKS)
  M->>G: REST call, same Bearer token
  G->>G: verify token, sign principal (no step-up)
```

### Keycloak realm

The dev realm (`dev/keycloak/realm-atelier.json`) contains everything below; replicate it in production:

- Client scope **`mcp`** (optional, shown on the consent screen) with an *Audience* mapper whose
  *Included Custom Audience* is the MCP resource URL (`https://mcp.atelier-maker.fr/mcp`), access token only.
  Add it to the realm **default optional client scopes** so that registered clients receive it. The realm
  export keeps Keycloak's built-in scopes explicitly: listing `clientScopes` in an import replaces them.
- **Client registration → anonymous access policies**: *Trusted Hosts* = `claude.ai`, `chatgpt.com`,
  `localhost`, `127.0.0.1` (client URIs must match, sending host not checked), *Consent Required*,
  *Full Scope Disabled*, *Max Clients* (200), *Allowed Client Scopes* = `mcp`, `offline_access`.
- PKCE S256 is advertised by Keycloak; registered clients are public (`token_endpoint_auth_method: none`).
- Redirect URIs used by the clients: `https://claude.ai/api/mcp/auth_callback` (Claude web, Desktop, mobile),
  `http://localhost:<port>/callback` (Claude Code), `https://chatgpt.com/connector_platform_oauth_redirect` or
  `https://chatgpt.com/connector/oauth/<id>` (ChatGPT).
- Client ID Metadata Documents (preferred by MCP 2025-11-25+) need Keycloak's experimental `cimd` feature and a
  client policy; Keycloak rejects ChatGPT's document, so DCR is the common path. Resource indicators
  (RFC 8707) are experimental in Keycloak (`resource-indicators`); the audience mapper gives the same binding.

## Tools

`tools/list` is about 4.4 kB (≈ 1.2 k tokens) for 10 tools:

| Tool | Annotation | Backed by |
|---|---|---|
| `search` | read-only | `GET /v1/search` |
| `whoami` | read-only | `GET /v1/members/me` (profile: `id`, `name`, `email`) |
| `find_members` | read-only | `GET /v1/members` |
| `find_items` | read-only | `GET /v1/inventory/items` |
| `list_borrowings` | read-only | `GET /v1/borrowing/sheets` |
| `list_events` | read-only | `GET /v1/events` |
| `search_operations` | read-only | operation index (~380 public operations of every service spec) |
| `describe_operation` | read-only | compact contract: parameters, body (`*` = required) |
| `read_operation` | read-only | any `GET` operation |
| `call_operation` | destructive | any `POST`/`PUT`/`PATCH`/`DELETE` operation (clients ask for confirmation) |

Operation IDs are `<service>.<operationId>` (the prefix may be omitted when unique). Search results flag
`[step-up: web app only]` (permissions marked sensitive in the catalogue with no alternative, or documented
step-up) and `[upload: web app only]` (non-JSON bodies); such calls are refused without reaching the gateway.
`admin: true` sends `X-Atl-Admin-Mode: 1` for elevated permissions.

Answers are compacted: null and empty values dropped, strings over 800 bytes trimmed, default page size
`MCP_DEFAULT_LIMIT` (10) when the caller gives none, `next_cursor` returned as is, and pages larger than
`MCP_MAX_RESULT_BYTES` cut to the items that fit with a `truncated` hint (the cursor is then dropped so that
no item is skipped). Errors are tool results (`isError`) with the problem code and detail.

## Dependencies

- Services: **gateway** (every call), Keycloak (OIDC discovery and JWKS).
- Libraries: `config`, `httpx`, `logging`, `telemetry`, `catalog` (sensitive permissions), the MCP Go SDK
  (`github.com/modelcontextprotocol/go-sdk`), `go-oidc`.

## Inputs and outputs

| Kind | Name | Notes |
|---|---|---|
| HTTP | `POST /mcp` | JSON-RPC (MCP); `GET`/`DELETE` answer 405 (stateless) |
| HTTP | `GET /.well-known/oauth-protected-resource[/mcp]` | RFC 9728 metadata, CORS `*` |
| HTTP out | gateway `/v1/*` | caller's `Authorization`, `X-Forwarded-For` (client IP), `X-Request-Id`, trace context |

## Environment

See `services/mcp/README.md`. Locally the compose `apps` profile runs it on port 8096 with
`MCP_DEV_TOKENS=true`: use an API key, or the `atl_session` cookie value of a dev login as bearer token. For
OAuth, start Keycloak (`make up-full`), run the gateway and mcp on the host with
`OIDC_ISSUER_URL=http://localhost:8180/realms/atelier` (plus `OAUTH_AUDIENCES=http://localhost:8096/mcp` on
the gateway) and point an MCP client (e.g. MCP Inspector, Claude Code) at `http://localhost:8096/mcp`.
