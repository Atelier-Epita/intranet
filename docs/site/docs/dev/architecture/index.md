---
title: Architecture overview
sidebar_label: Overview
description: Services, responsibilities and the overall shape of the system.
---

# Architecture overview

Every service owns its MongoDB database (or immudb for audit), is stateless and scales horizontally.
The public API is REST/JSON behind a custom Go gateway; services talk to each other through ConnectRPC
(synchronous queries) and Kafka (events).

```mermaid
flowchart TB
  browser[Browser / web SSR] -->|HTTPS, cookie atl_session| gw
  device[Scripts and devices] -->|HTTPS, Bearer API key| gw
  subgraph edge[Edge]
    gw[gateway]
  end
  gw -->|OIDC + PKCE| kc[(Keycloak)]
  gw -->|sessions, rate limits, caches| valkey[(Valkey)]
  gw -->|/v1/authz, /v1/public/settings| authz
  gw -->|/v1/members| members
  gw -->|/v1/audit| audit
  gw -. RPC .-> authz
  members -. RPC .-> authz
  audit -. RPC .-> authz
  authz --> permify[(Permify)]
  authz --> m1[(MongoDB authz)]
  members --> m2[(MongoDB members)]
  members --> gws[(Google Workspace)]
  members --> kc
  audit --> immudb[(immudb)]
  gw -->|/v1/files| files
  gw -->|/v1/inventory| inventory
  gw -->|/v1/events, /v1/public/events, /v1/public/calendar| events
  files & inventory & events -. RPC .-> authz
  files --> m3[(MongoDB files)]
  files --> s3[(S3 Garage)]
  inventory --> m4[(MongoDB inventory)]
  events --> m5[(MongoDB events)]
  events --> gcal[(Google Calendar)]
  gw & authz & members & files & inventory & events ==>|outbox / async| kafka[[Kafka]]
  kafka ==> audit & authz & members & gw & files & inventory & events
```

Routes for files, inventory and events come from the compose `GATEWAY_ROUTES`; borrowing (in progress) and vision
are not shown.

## Services

| Service | Lang | Responsibility | Status |
|---|---|---|---|
| [gateway](../services/gateway.md) | Go | Routing, browser sessions (BFF), API keys, principal signing, rate limiting, public cache, security headers, dev login | Implemented |
| [authz](../services/authz.md) | Go | Permission catalogue, roles, grants, API keys, Permify facade, Keycloak role sync, login history, organization settings | Implemented |
| [members](../services/members.md) | Go | Profiles, Workspace + Keycloak provisioning, membership terms, statuses, mandates, trainings, history, erasure | Implemented |
| [audit](../services/audit.md) | Go | Kafka → immudb writer, audit query API | Implemented |
| [vision](../services/vision.md) | Python | CNI / EPITA card extraction, QR detection (stateless) | Implemented |
| [files](../services/files.md) | Go | Attachments, upload pipeline, presigned URLs | Implemented |
| [inventory](../services/inventory.md) | Go | Items, consumables, locations, stock, maintenance, issues, labels | Implemented |
| [events](../services/events.md) | Go | Events, recurrence, ICS feeds, Google Calendar push | Implemented |
| [borrowing](../services/borrowing.md) | Go | Borrowing sheets, external persons, encrypted ID documents | In progress |
| [bank-sync](../services/bank-sync.md) | Go | Read-only bank synchronisation (Wise, Enable Banking), consent tracking | Implemented |
| projects, finance, notifications, search, devices | Go | See `docs/specs/architecture.md` | Not started |
| web | TS | TanStack Start frontend (SSR public pages) | Public pages, members, profile, administration |

## Principles

- **Deny by default**: every permission is declared in `pkg/catalog` and checked through authz.
- **Every write is audited**, sensitive reads and every API key call too; audit records hold identifiers only.
- **No PII in Kafka in clear**: PII in event payloads is encrypted per subject ([encryption](./encryption.md)).
- **Graceful degradation**: rate limits and caches fail open, Kafka publishing from the gateway is buffered,
  OIDC discovery is lazy.
- **Configuration through env vars only**, no data on local volumes (databases and S3 only).

Read next: [communication](./communication.md), [CQRS and outbox](./cqrs.md), [Kafka topics](./kafka.md),
[identity](./identity.md), [authorization](./authorization.md), [main flows](./flows.md).
