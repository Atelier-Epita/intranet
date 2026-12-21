# Phase 1 service contracts

Internal reference shared by the phase 1 services (gateway, authz, members, audit).
Specs: `docs/specs/architecture.md`, `docs/specs/security.md`. Reference implementation: `services/audit`.

## Service conventions

```
services/<name>/
  cmd/<name>/main.go     wiring only (config, telemetry, stores, server, consumers)
  internal/config/       env loading (pkg/config)
  internal/<domain>/     domain logic: commands (write side) and queries (read side)
  internal/api/          Gin handlers, request/response DTOs
  internal/store/        persistence
  openapi.yaml           OpenAPI 3.1 of the public API
```

- Shared libs in `pkg/` only (do not modify them from a service; report missing features).
- Every handler error goes through `httpx.Fail` with a `problem.*` value.
- Every write: `eventstore.Store.Save` (events + state + audit records in one transaction) or, for plain
  CRUD data, a Mongo transaction that also writes audit records through `outbox.Outbox`.
  The outbox relay (`outbox.NewRelay` + `kafkax.Producer`) runs in every writing service.
- Every list endpoint: `pagination.Parse` + `pagination.NewPage`, ascending `_id` cursor unless specified.
- Soft delete: `deleted_at`, `purge_at` fields; queries use `mongox.NotDeleted`.
- PII: encrypted with `cryptox.Keyring` (subject = Keycloak user ID or external person ID) in event payloads;
  never in audit records.
- Unit tests with fakes + integration tests with `mongotest` / `kafkatest` (skipped with `-short`).

## Ports (local)

| Service  | HTTP  | Notes                                   |
|----------|-------|-----------------------------------------|
| gateway  | 8080  | public entry point                      |
| authz    | 8081  | REST + ConnectRPC (`/authz.v1.AuthzService/*`) on the same port |
| members  | 8082  |                                         |
| audit    | 8083  |                                         |
| web      | 3000  |                                         |

## Common env vars

`APP_ENV`, `HTTP_ADDR`, `LOG_LEVEL`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `KAFKA_BROKERS`, `MONGO_URI`, `MONGO_DATABASE`,
`VALKEY_ADDR`, `PRINCIPAL_PUBLIC_KEY` (base64 Ed25519 public key; dev pair in `docker-compose.yml`), `PRINCIPAL_SIGNING_KEY` (gateway, and services
that need a service identity), `AUTHZ_URL`, `CRYPTO_KEK_SOURCE` / `CRYPTO_KEK`.

## Identity

- Users: Keycloak `sub` (UUID). Dev login user `admin` has the fixed ID `00000000-0000-4000-8000-000000000001`.
- Principal token: `pkg/principal`, header `X-Atl-Principal`, signed by the gateway only (services may sign
  `KindService` tokens for background jobs when they hold the signing key).
- Admin mode: client header `X-Atl-Admin-Mode: 1` → `Principal.AdminMode`.
- Step-up: `Principal.ACR == "passkey"` and `AuthTime` within 15 minutes.

## Routing (gateway → services)

| Prefix                         | Upstream | Auth                     |
|--------------------------------|----------|--------------------------|
| `/v1/auth/*`                   | gateway  | handled by the gateway   |
| `/v1/public/settings`          | authz    | anonymous, cached        |
| `/v1/public/events`            | events   | anonymous, cached (later)|
| `/v1/authz/*`                  | authz    | authenticated            |
| `/v1/members/*`                | members  | authenticated            |
| `/v1/audit/*`                  | audit    | authenticated            |
| `/v1/search`                   | search   | authenticated (later)    |

Upstreams come from env `GATEWAY_ROUTES` (`prefix=url,prefix=url`); an unconfigured upstream answers 503.

Public settings return an empty legacy `contact_email`, an optional `contact_email_image` path and spoken
FR/EN `contact_email_alt` labels. `/v1/public/settings/contact-email.svg` renders the configured address as
glyph outlines (no text nodes), cached for five minutes. Authenticated organization settings retain the
plain address for administration and finance; public pages link to their contact section instead of `mailto:`.

## Authorization model (authz)

- Organization ARN: `atl:settings:*:organization/main`. Site ARN: `atl:settings:<site>:site/<site>`.
  Project ARN: `atl:projects:<site>:project/<id>`.
- Resource ARNs follow `atl:<service>:<site>:<type>/<id>`; the Permify entity is `<service>_<type>`.
- Callers pass the resource ARN plus its parents (site, project) in `Check`; authz turns parents into
  contextual tuples, so services never write resource tuples.
- Grants: (role, permission, ARN pattern). Pattern levels: organization (`atl:<svc>:*:<type>/*`),
  site (`atl:<svc>:<site>:<type>/*`), project (`atl:projects:<site>:project/<id>/*`), single resource.
- Project roles can only hold `catalog.Project` permissions on their own project. Project owner holds all
  project permissions on it.
- Elevated permissions require admin mode; sensitive permissions require step-up.
- API keys: effective = key grants ∩ owner permissions (user-owned); project-owned keys only hold project roles.
- authz MongoDB is the source of truth for roles/grants/assignments; Permify is rebuilt from it at startup
  (memory engine locally) and kept in sync on every change.

## Kafka topics (phase 1)

| Topic                    | Producer | Consumers         |
|--------------------------|----------|-------------------|
| `audit.records.v1`       | all      | audit             |
| `authz.role.v1`          | authz    | members (history) |
| `authz.assignment.v1`    | authz    | members (history) |
| `authz.apikey.v1`        | authz    | gateway (cache invalidation) |
| `members.member.v1`      | members  | authz (erasure: revoke keys/assignments), search later |
| `gateway.session.v1`     | gateway  | authz (login history), members (profile at first login) |

Event type = `<service>.<aggregate>.<event>` (e.g. `members.member.created`), CloudEvents JSON, key = aggregate ID.
