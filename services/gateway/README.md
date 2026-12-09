# gateway

Public entry point (port 8080): browser sessions (OIDC + PKCE, BFF), API keys, OAuth bearer access tokens
(MCP connectors), principal signing,
rate limiting, public cache, security headers and routing to services. API: `openapi.yaml`.

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | `production` | `development`, `test` or `production` |
| `HTTP_ADDR` | `:8080` | Listen address |
| `LOG_LEVEL`, `OTEL_EXPORTER_OTLP_ENDPOINT` | `info`, empty | Logging and tracing |
| `PRINCIPAL_SIGNING_KEY` | required | Base64 Ed25519 seed signing `X-Atl-Principal` |
| `VALKEY_ADDR`, `VALKEY_PASSWORD` | `localhost:6379`, empty | Sessions, flows, rate limits, caches |
| `KAFKA_BROKERS` | `localhost:19092` | Audit records, session events, API key invalidation |
| `AUTHZ_URL` | `http://localhost:8081` | authz ConnectRPC endpoint |
| `GATEWAY_ROUTES` | phase 1 table | `prefix=url,...`, longest prefix wins; unrouted paths answer 503 |
| `UPSTREAM_TIMEOUT` | `30s` | Time to wait for upstream response headers |
| `WEB_ORIGINS` | `http://localhost:3000` | Allowed browser origins (CORS and CSRF) |
| `WEB_URL` | first origin | Web app base URL for post-login redirects |
| `TRUSTED_PROXIES` | none | CIDRs allowed to set `X-Forwarded-For` |
| `MAX_BODY_BYTES` | `10485760` | Request body limit |
| `AUTH_DEV_LOGIN` | `false` | Dev login (development only; refused at startup in production) |
| `AUTH_DEV_USERNAME`, `AUTH_DEV_PASSWORD` | `admin`, `admin` | Dev login credentials |
| `OIDC_ISSUER_URL` | empty | Enables OIDC (e.g. `http://localhost:8180/realms/atelier`); required in production |
| `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` | `intranet`, empty | Confidential client |
| `OIDC_REDIRECT_URL` | `http://localhost:8080/v1/auth/callback` | Callback URL |
| `OIDC_POST_LOGOUT_REDIRECT_URL` | `WEB_URL/` | Where the IdP returns after logout |
| `OIDC_SCOPES` | `openid,profile,email` | Requested scopes |
| `OAUTH_AUDIENCES` | empty | Access token audiences accepted as `Bearer` (e.g. the MCP server URL `https://mcp.atelier-maker.fr/mcp`); needs `OIDC_ISSUER_URL`. Such callers never carry a step-up |
| `OIDC_STEP_UP_ACR` | `passkey` | Session ACR set by a second factor step-up (must match authz `STEP_UP_ACR`) |
| `SESSION_IDLE_TIMEOUT`, `SESSION_ABSOLUTE_LIFETIME` | `2h`, `12h` | Session lifetimes |
| `SESSION_COOKIE_SECURE` | `true` except development | Must stay `true` in production |
| `AUTH_FLOW_TTL` | `10m` | Lifetime of a pending login (state, nonce, PKCE verifier) |
| `APIKEY_CACHE_TTL` | `1m` | API key validation cache |
| `RATE_LIMIT_ENABLED`, `RATE_LIMIT_WINDOW` | `true`, `1m` | Fixed-window limits (fail open) |
| `RATE_LIMIT_AUTH`, `RATE_LIMIT_PUBLIC`, `RATE_LIMIT_ANONYMOUS` | `30`, `300`, `120` | Per IP, anonymous callers |
| `RATE_LIMIT_AUTHENTICATED` | `1200` | Per user or API key |
| `RATE_LIMIT_AUTH_FAILURES` | `10` | Failed logins / API keys per IP |
| `PUBLIC_CACHE_TTL`, `PUBLIC_CACHE_MAX_BYTES` | `30s`, `1048576` | `/v1/public/*` GET cache (`0s` disables) |
| `EVENT_BUFFER` | `1024` | Async Kafka buffer (overflow is dropped and logged) |

## Tests

`go test -short ./...` runs unit tests (miniredis, fake OIDC provider, fake authz).
`go test ./...` also runs integration tests with Valkey and Kafka containers
(or `VALKEY_TEST_ADDR` / `KAFKA_TEST_BROKERS`).
