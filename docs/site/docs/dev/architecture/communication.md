---
title: Communication
description: REST conventions, internal calls, gateway routes and the CloudEvents envelope.
---

# Communication

| Channel | Use | Conventions |
|---|---|---|
| REST through the gateway | Public API | `/v1/`, one OpenAPI file per service |
| ConnectRPC | Questions to [authz](../api/rpc-authz.md) | `proto/`, generated into `pkg/gen` |
| Internal REST | Calls between services | `pkg/svcclient`, with the caller's principal or a service principal |
| Kafka | Events | See [Kafka topics](./kafka.md) |

Devices and integrations only use the REST API; Kafka is internal.

## REST conventions

| Topic | Rule |
|---|---|
| Errors | `application/problem+json` (RFC 9457): `type`, `title`, `status`, stable `code`, optional `detail`, `instance`, and `fields` for validation errors |
| Lists | `limit` (default 25, at most 200) and an opaque `cursor`; the answer holds `items` and `next_cursor` (absent on the last page) |
| Request ID | `X-Request-Id`, reused when well formed, copied to logs and audit records |
| Health | `/healthz` and `/readyz`; metrics are on their own private port |

## Gateway routes

`GATEWAY_ROUTES` lists `prefix=url` pairs; the longest prefix wins, and a prefix matches whole path segments. The
default covers every service below. An unrouted `/v1/*` path answers 503, a path outside `/v1/` 404.

| Prefix | Service |
|---|---|
| `/v1/auth` | gateway itself |
| `/v1/authz`, `/v1/public/settings` | authz |
| `/v1/members` | members |
| `/v1/audit` | audit |
| `/v1/files` | files |
| `/v1/inventory` | inventory |
| `/v1/events`, `/v1/public/events`, `/v1/public/calendar`, `/v1/public/calendar.ics` | events |
| `/v1/borrowing` | borrowing |
| `/v1/projects` | projects |
| `/v1/finance` | finance |
| `/v1/bank` | bank-sync |
| `/v1/notifications` | notifications |
| `/v1/search` | search |
| `/v1/devices` | devices |
| `/v1/sales` | sales |
| `/v1/discord` | discord |
| `/v1/shortlinks` | shortlinks |

`signatures` and `vision` are never routed; `mcp` has its own host. The anonymous routes are listed in
[access levels](../api/access-levels.md#public-endpoints).

## Event envelope

Events are CloudEvents 1.0 in structured JSON (`pkg/cloudevent`):

| Attribute | Content |
|---|---|
| `id`, `time`, `source` | ULID, date and producing service |
| `type` | `<service>.<aggregate>.<event>`, for example `members.member.created` |
| `subject` | Aggregate ID, also the Kafka key |
| `data` | JSON payload |
| `traceparent` | W3C trace, so that consumers continue it |
| `atlactorkind`, `atlactorid` | Who caused the event |
| `atlsite`, `atlversion` | Site and version of the aggregate |
