---
title: Project structure
description: Repository layout, service layout and the conventions every service follows.
---

# Project structure

| Path | Content |
|---|---|
| `pkg/` | [Shared Go libraries](./libraries.md), one module; `pkg/gen` is generated |
| `services/<name>/` | One Go module per service (Python for `vision`) |
| `services/Dockerfile` | Image of every Go service (`--build-arg SERVICE=<name>`) |
| `proto/` | [Internal RPC](./api/rpc-authz.md) definitions |
| `web/` | Web app |
| `docs/specs/` | Specifications and decisions |
| `docs/dev/` | CI and homepage notes |
| `docs/site/` | This site |
| `deploy/helm/intranet/` | Helm chart |
| `dev/` | Local configuration: Garage, Keycloak realm, Documenso, monitoring |
| `tools/` | Lint wrapper and commit message check |
| `.forgejo/` | CI workflows |

## Service layout

| Path in the service | Content |
|---|---|
| `cmd/<name>/main.go` | Wiring only, through `pkg/service` |
| `internal/config/` | Env vars, read with `pkg/config` |
| `internal/<domain>/` | Commands and queries of one aggregate |
| `internal/api/` | Gin handlers and DTOs |
| `internal/store/` | Collections and indexes |
| `internal/clients/` | Calls to other services, through `pkg/svcclient` |
| `openapi.yaml` | OpenAPI 3.1 of the public API |

## Conventions

- Errors go through `httpx.Fail` with a `problem` value.
- A write saves the state, the events and the audit record in one transaction. See
  [CQRS and outbox](./architecture/cqrs.md).
- Lists use a cursor, ascending by ID unless the page of the service says otherwise.
- Deleting sets `deleted_at` and `purge_at`; a leased job purges later.
- A sub-resource has its own ULID and is checked against its parent resource.
- Site IDs are slugs managed in authz (`paris`, `strasbourg`). A document that belongs to a site stores `site_id`.
- `/internal/v1/*` and `/hooks/*` routes are never routed by the gateway.

The dependencies of each service are in the [service list](./services/index.md); the asynchronous links are in
the [Kafka topics](./architecture/kafka.md).
