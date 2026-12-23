# Architecture

## Services

Each service owns its MongoDB database and is stateless, so it scales horizontally. The list, with ports, storage and
dependencies, is in [services](../site/docs/dev/services/index.md).

Permify keeps its relationships in PostgreSQL; the MongoDB of authz is the source of truth and Permify is reconciled
from it. Documenso (AGPL, unmodified image, own PostgreSQL database) is only called by `signatures`, on behalf of `borrowing`, `finance` and `members`.

## Repository layout

```
pkg/                  shared Go libraries (one module)
services/<name>/      one Go module per service (Python for vision)
proto/                internal RPC definitions
web/                  frontend
docs/                 specs and Docusaurus site
deploy/helm/          Helm chart
dev/, tools/          local stack configuration, scripts
docker-compose.yml    local stack
```

## Communication

- **Public API**: REST/JSON through the gateway under `/v1/`, one OpenAPI 3.1 file per service, cursor pagination.
  Devices only use this API.
- **Internal calls**: ConnectRPC to authz; HTTP between the other services, always with the signed identity of the
  caller or of the service.
- **Events**: Kafka, topics `<service>.<aggregate>.v1`, CloudEvents envelope, JSON, keyed by aggregate ID.
- The gateway sends the identity in `X-Atl-Principal`, a short-lived signed token. Services never trust an identity
  given by the client.

## CQRS with lightweight event sourcing

1. A command loads the current state of the aggregate, checks it and produces events.
2. One MongoDB transaction appends the events (unique `aggregate_id` + `version`), replaces the current state and adds
   the messages and audit records to the `outbox`.
3. A relay, held by one replica through a lease, reads the outbox and publishes to Kafka.

Simple reads use the current state. Views across services are projections built from Kafka and can be rebuilt.
Versioned documents without an event log (settings, catalogues, finance documents) follow the same transaction.

## Shared libraries

Anything two services need goes in `pkg/`. See [shared libraries](../site/docs/dev/libraries.md).

## Observability

- OpenTelemetry in every service: traces to Tempo, metrics to Prometheus, JSON logs to Loki.
- Request and trace IDs follow HTTP, RPC and Kafka.
- `/healthz` (liveness) and `/readyz` (dependencies).
- Alerts go from Alertmanager to notifications and to the alert mailing list.
