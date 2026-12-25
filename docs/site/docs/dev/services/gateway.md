---
title: gateway
description: Public entry point — browser sessions, API keys, bearer tokens, rate limits, public cache and routing.
---

# gateway

The only public entry point (`api.atelier-maker.fr`). It authenticates the caller, signs the
[principal token](../architecture/identity.md#principal-token) and proxies `/v1/*` to the services. It takes no
authorization decision and has no database other than Valkey.

OpenAPI: [gateway](/dev/api/gateway). Routes: [communication](../architecture/communication.md#gateway-routes).

## Request pipeline

Security headers, CORS, path cleaning, body limit, origin check, identity, rate limit, audit of API key calls, then
the `/v1/auth/*` handlers or the public cache and the proxy.

| Step | Rule |
|---|---|
| Origin check | Unsafe methods must come from `WEB_ORIGINS`; API keys are exempt |
| Rate limit | Fixed windows in Valkey: per user or key, or per IP for anonymous callers. Let through when Valkey is down |
| Public cache | `GET /v1/public/*`, by path, query and language; never a `private` or `no-store` answer |
| API key | Validated by authz, cached for `APIKEY_CACHE_TTL`, dropped when the key changes. Networks and expiry are checked here |
| Device key | Only accepted under `/v1/devices/agent/` |

## Credentials

| Credential | Accepted when |
|---|---|
| `atl_session` cookie | The session exists in Valkey |
| `Bearer atl_…` | API key valid for authz |
| `Bearer` Keycloak access token | Its audience is in `OAUTH_AUDIENCES`; used by [mcp](./mcp.md) |
| `Bearer` session ID | Development login only |

A bearer credential never carries a step-up. A refused one is audited and counts in `RATE_LIMIT_AUTH_FAILURES`.

- **Login**: the state, nonce and PKCE verifier are kept in Valkey, once, for `AUTH_FLOW_TTL`. The `atl_login`
  cookie (path `/v1/auth`) ties them to the browser that started the login.
- **Refresh**: Keycloak tokens are renewed 30 s before they expire. If Keycloak refuses, the session ends.

:::caution Realm timeouts
The realm's *SSO Session Idle* and *SSO Session Max* must be at least `SESSION_IDLE_TIMEOUT` and
`SESSION_ABSOLUTE_LIFETIME`. With Keycloak's defaults, users are signed out after 30 minutes without activity.
:::

## Client address

The address used by the rate limits, the audit and the API key allow-lists is the last one of `X-Forwarded-For` that is
not in `TRUSTED_PROXIES`, and only when the connection comes from one of these networks. The web server renders pages for
visitors: it forwards the header it received followed by the address of its peer. A visitor may add addresses to the
header, never choose the retained one. `X-Real-IP` is ignored.

When the list is empty in production, a warning is logged: every visitor then has the address of the proxy.

## Events and audit

| Topic | Content |
|---|---|
| out `gateway.session.v1` | `created`, `failed`, `ended`: user ID, IP, user agent, method, reason; also step-ups |
| out `audit.records.v1` | `gateway.session.create`, `login`, `end`, `bearer`; `gateway.apikey.authenticate`, `request`; `gateway.oauth.authenticate` |
| in `authz.apikey.v1` | Drops the cached key when it is rotated, revoked, suspended or resumed |

They go through a memory buffer, dropped with a log line when it is full.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Signs principal tokens |
| `VALKEY_ADDR`, `VALKEY_PASSWORD` | `localhost:6379`, empty | Sessions, limits, caches; the password is required in production |
| `VALKEY_TLS`, `VALKEY_CA_FILE` | `false`, empty | TLS of Valkey |
| `GATEWAY_ROUTES` | every service on localhost | `prefix=url,…` |
| `UPSTREAM_TIMEOUT` | `30s` | Wait for the headers of a service |
| `WEB_ORIGINS` | `http://localhost:3000` | Allowed browser origins |
| `WEB_URL` | first origin | Where the browser returns after login |
| `TRUSTED_PROXIES` | none | Networks allowed to set `X-Forwarded-For`: the edge proxy, the web server and mcp |
| `MAX_BODY_BYTES` | `10485760` | Largest request body |
| `AUTH_DEV_LOGIN` | `false` | Development login; refused in production |
| `AUTH_DEV_USERNAME`, `AUTH_DEV_PASSWORD` | `admin`, `admin` | Its credentials |
| `OIDC_ISSUER_URL` | empty | Keycloak realm; required in production |
| `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` | `intranet`, empty | Confidential client |
| `OIDC_REDIRECT_URL` | `http://localhost:8080/v1/auth/callback` | Callback |
| `OIDC_POST_LOGOUT_REDIRECT_URL` | `WEB_URL/` | After the Keycloak logout |
| `OIDC_SCOPES` | `openid,profile,email` | Requested scopes |
| `OIDC_STEP_UP_ACR` | `passkey` | Must match `STEP_UP_ACR` of authz |
| `OAUTH_AUDIENCES` | empty | Audiences of accepted access tokens; needs `OIDC_ISSUER_URL` |
| `SESSION_IDLE_TIMEOUT`, `SESSION_ABSOLUTE_LIFETIME` | `2h`, `12h` | Session lifetime |
| `SESSION_COOKIE_SECURE` | `true` except in development | Must stay `true` in production |
| `AUTH_FLOW_TTL` | `10m` | Time to complete a login |
| `APIKEY_CACHE_TTL` | `1m` | API key cache |
| `RATE_LIMIT_ENABLED`, `RATE_LIMIT_WINDOW` | `true`, `1m` | Rate limit |
| `RATE_LIMIT_AUTH`, `RATE_LIMIT_PUBLIC`, `RATE_LIMIT_ANONYMOUS` | `30`, `300`, `120` | Anonymous requests per IP |
| `RATE_LIMIT_AUTHENTICATED` | `1200` | Requests per user or key |
| `RATE_LIMIT_AUTH_FAILURES` | `10` | Failed logins and keys per IP |
| `PUBLIC_CACHE_TTL`, `PUBLIC_CACHE_MAX_BYTES` | `30s`, `1048576` | Public cache; `0s` disables it |
| `EVENT_BUFFER` | `1024` | Size of the Kafka buffer |
