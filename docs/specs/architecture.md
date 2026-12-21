# Architecture

## Services

Each service owns its MongoDB database and is stateless (horizontally scalable).
Permify persists its relationships in PostgreSQL; authz MongoDB stays the source of truth and Permify is
reconciled from it.

| Service         | Lang   | Responsibility                                                                                   |
|-----------------|--------|--------------------------------------------------------------------------------------------------|
| `gateway`       | Go     | Custom gateway: routing, JWT / API key validation, IP restrictions, rate limiting, request audit, dev login |
| `authz`         | Go     | Permission catalogue, roles, grants, API keys, Permify facade, Keycloak role sync, login history |
| `members`       | Go     | Profiles, Workspace + Keycloak provisioning, membership terms, statuses, trainings, history       |
| `audit`         | Go     | Kafka → immudb writer, audit query API                                                           |
| `inventory`     | Go     | Items, consumables, locations, stock, maintenance, issues, labels                                |
| `borrowing`     | Go     | Borrowing sheets, external persons, encrypted ID documents, photos                               |
| `vision`        | Python | Stateless: CNI / EPITA card extraction (MRZ + lightweight OCR), QR code detection in photos      |
| `events`        | Go     | Events, recurrence, ICS feeds, Google Calendar push                                              |
| `projects`      | Go     | Projects, project roles, needs, products, costs, files                                           |
| `finance`       | Go     | Customers, suppliers, quotes, invoices, credit notes, Factur-X, purchases, expenses, budgets, FEC |
| `bank-sync`     | Go     | Bank providers (Wise API, PSD2 aggregator for LCL), read-only sync, consent renewal             |
| `signatures`    | Go     | Electronic signature through Documenso: owner PDFs sent for signing, signed copy archived in S3   |
| `notifications` | Go     | In-app center, e-mail, Discord webhooks, signed generic webhooks, preferences                    |
| `files`         | Go     | Presigned URLs, upload pipeline (webp conversion, EXIF strip, SVG sanitising)                    |
| `search`        | Go     | OpenSearch indexing from Kafka, permission-filtered fuzzy search                                 |
| `devices`       | Go     | Device registry, label printing (mock), Moonraker sync, Cricut / embroidery libraries            |
| `sales`         | Go     | Product catalogue, categories with attribute schemas, variants, bundles, assets; orders next     |
| `discord`       | Go     | Discord bot: guild authorization, intranet role → Discord role sync, public events → Discord events ([spec](./discord.md)) |
| `shortlinks`    | Go     | Short share links `<web>/s/<id>` to intranet pages (random URL-safe base64 IDs, 180-day lifetime) ([decision](./decisions/2026-12-21-short-links.md)) |
| `mcp`           | Go     | Stateless MCP server for AI assistants: curated tools + OpenAPI-driven operations via the gateway |
| `web`           | TS     | TanStack Start frontend (SSR public pages)                                                       |
| `docs`          | —      | Docusaurus (user + developer documentation)                                                      |
| `documenso`     | —      | Third-party e-signature server (AGPL, unmodified image, own Postgres), only called by `signatures` |

## Repository layout

```
go.work
pkg/                  shared Go libraries (one module)
services/<name>/      one Go module per service (Python for vision)
proto/                internal RPC definitions
web/                  frontend
docs/                 specs + Docusaurus (moved out later)
tools/                scripts (moved out later)
docker-compose.yml    local stack
```

## Communication

- **External / public API**: REST/JSON through the gateway, `/v1/` URL versioning, OpenAPI 3.1 spec per service,
  cursor-based pagination. Devices only use this HTTP API.
- **Internal sync calls**: ConnectRPC (gRPC compatible) for queries that need an immediate answer
  (permission checks, lookups).
- **Internal async**: Kafka, topics `<service>.<aggregate>.v1`, CloudEvents envelope, JSON payloads described by
  JSON Schema, keyed by aggregate ID.
- The gateway forwards the authenticated identity to services in signed internal headers
  (`X-Atl-Principal`, short-lived internal JWT); services never trust client-provided identity headers.

## CQRS with lightweight event sourcing

Write side, per aggregate:
1. A command handler loads the aggregate state (current-state document), validates, produces domain events.
2. In one MongoDB transaction:
   - append events to the `events` collection (`aggregate_id`, `version`, `type`, `data`, `meta`),
     unique index on (`aggregate_id`, `version`) for optimistic concurrency;
   - update the current-state document (acts as snapshot);
   - append an audit record to the outbox.
3. A relay (change stream on `events` / outbox, with resume token) publishes to Kafka.

Read side:
- Simple reads use the current-state documents (with indexes, `secondaryPreferred`).
- Cross-aggregate or cross-service views are projections built from Kafka events, rebuildable by replay.

Not every collection is event sourced: configuration-like data (settings, catalogues) may use plain CRUD with audit.

## Shared libraries (`pkg/`)

config (env), logging (slog JSON), OpenTelemetry, HTTP server (Gin) bootstrap, errors (problem+json),
pagination, principal / auth middleware, event store + outbox relay, Kafka, audit records, crypto (envelope encryption),
CSV bulk import/export, soft delete, i18n keys.

## Observability

- OpenTelemetry SDK in every service (traces → Tempo, metrics → Prometheus, logs JSON → Loki).
- Request ID / trace ID propagated through HTTP, ConnectRPC and Kafka headers.
- Health endpoints: `/healthz` (liveness), `/readyz` (readiness, dependencies).
- Alerts → Alertmanager → notifications service + alert mailing list.
