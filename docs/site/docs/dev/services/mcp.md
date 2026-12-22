---
title: mcp
description: Model Context Protocol server for Claude, ChatGPT and other AI assistants.
---

# mcp

Lets AI assistants use the intranet for a member, over the
[Model Context Protocol](https://modelcontextprotocol.io) (Streamable HTTP, stateless) at `/mcp`. Each tool call is a
REST call to the gateway with the credential of the caller: rights, audit and rate limits are those of the API. It
has no database.

## Authentication

| Credential | Accepted when |
|---|---|
| Keycloak access token | Its audience is `MCP_AUDIENCE`; checked here and by the gateway |
| API key | The gateway accepts it; cached for `TOKEN_CACHE_TTL` |
| Development session ID | `MCP_DEV_TOKENS=true` |

A client without a token gets a 401 that points to `/.well-known/oauth-protected-resource/mcp`. It registers itself
in Keycloak, then logs the member in with PKCE.

On the gateway, `OAUTH_AUDIENCES` must include `MCP_RESOURCE_URL`, and `TRUSTED_PROXIES` the MCP pods, so that the
networks of an API key are checked against the real client.

### Keycloak realm

The development realm (`dev/keycloak/realm-atelier.json`) has this configuration. Production needs the same:

- An optional client scope `mcp` with an *Audience* mapper: *Included Custom Audience* is the resource URL
  (`https://mcp.atelier-maker.fr/mcp`), in the access token only. Add it to the default optional scopes of the realm.
- Anonymous client registration, with the policies *Trusted Hosts* (`claude.ai`, `chatgpt.com`, `localhost`,
  `127.0.0.1`; client URIs must match), *Consent Required*, *Full Scope Disabled*, *Max Clients* (200) and *Allowed
  Client Scopes* (`mcp`, `offline_access`).

| Client | Redirect URI |
|---|---|
| Claude | `https://claude.ai/api/mcp/auth_callback` |
| Claude Code | `http://localhost:<port>/callback` |
| ChatGPT | `https://chatgpt.com/connector_platform_oauth_redirect`, `https://chatgpt.com/connector/oauth/<id>` |

## Tools

| Tool | Use |
|---|---|
| `search`, `whoami` | Search bar; profile of the caller |
| `find_members`, `find_items`, `list_borrowings`, `list_events` | Main lists |
| `search_operations`, `describe_operation` | Find an API operation and its parameters |
| `read_operation` | Call any `GET` operation |
| `call_operation` | Call any other operation; clients ask the member to confirm |

- Operations come from the OpenAPI files, copied into the service. After an API change, run `go generate ./...` in
  `services/mcp`; a test fails when the copy is old.
- Operations that need a step-up or a file upload are refused: they are only possible in the web app.
- `admin: true` turns on the admin mode.
- Answers are shortened: no empty value, texts cut at 800 bytes, whole answer at `MCP_MAX_RESULT_BYTES`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `GATEWAY_URL` | `http://localhost:8080` | Gateway |
| `MCP_RESOURCE_URL` | `http://localhost:8096/mcp` | Public URL of the server |
| `OIDC_ISSUER_URL` | empty | Keycloak realm; required in production |
| `MCP_AUDIENCE` | `MCP_RESOURCE_URL` | Expected audience |
| `MCP_SCOPES` | `mcp` | Advertised scopes |
| `MCP_ALLOWED_ORIGINS` | none | Browser origins; any other gets 403 |
| `TRUSTED_PROXIES` | none | Networks allowed to set `X-Forwarded-For` |
| `MCP_DEV_TOKENS` | `false` | Development sessions |
| `WEB_URL` | `http://localhost:3000` | Web app, for actions only possible there |
| `MCP_DOCS_URL` | empty | Documentation link in the metadata |
| `UPSTREAM_TIMEOUT` | `30s` | Gateway calls |
| `TOKEN_CACHE_TTL` | `30s` | API key cache; `0s` disables it |
| `MCP_MAX_RESULT_BYTES`, `MCP_DEFAULT_LIMIT` | `24000`, `10` | Size of an answer, page size |

## Local use

In compose it listens on port 8096 and accepts an API key or the `atl_session` value of a development login. To try
OAuth, start Keycloak with `make up-full` and run the gateway and mcp on the host with
`OIDC_ISSUER_URL=http://localhost:8180/realms/atelier`, and `OAUTH_AUDIENCES=http://localhost:8096/mcp` on the
gateway.
