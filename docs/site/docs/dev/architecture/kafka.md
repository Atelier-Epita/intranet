---
title: Kafka topics
description: Topics, producers, consumers, event types and delivery guarantees.
---

# Kafka topics

Topics are named `<service>.<aggregate>.v1`, carry CloudEvents JSON keyed by aggregate ID (audit records are
plain JSON keyed by actor). Topics are auto-created locally.

## Implemented

| Topic | Producer | Event types | Consumers |
|---|---|---|---|
| `audit.records.v1` | gateway, authz, members, files, inventory, events (borrowing in progress) | `audit.Record` JSON (not a CloudEvent) | audit (→ immudb) |
| `authz.role.v1` | authz | `authz.role.created`, `updated`, `grants_replaced`, `deleted` | none yet |
| `authz.assignment.v1` | authz | `authz.assignment.created`, `removed` | members (role history) |
| `authz.apikey.v1` | authz | `authz.apikey.created`, `rotated`, `revoked` | gateway (API key cache invalidation) |
| `members.member.v1` | members | `members.member.created`, `updated`, `status_changed`, `deleted`, `restored`, `erased` | authz (`erased`: revoke keys, remove assignments, delete login history), files (`erased`: delete the member's files), borrowing (in progress, group `borrowing-erasure`), events (`erased`: revoke the calendar token, remove from invitations, group `events-erasure`) |
| `files.file.v1` | files | `files.file.uploaded`, `deleted` (identifiers only) | none yet |
| `gateway.session.v1` | gateway | `gateway.session.created`, `failed`, `ended` | authz (`created` and `failed` → login history), members (`created` → missing profile, group `members-login`) |
| `inventory.item.v1` | inventory | `inventory.item.created`, `updated`, `moved`, `status_changed`, `deleted`, `restored`, `purged` | none yet |
| `inventory.stock.v1` | inventory | `inventory.stock.moved`, `low` | none yet (notifications later) |
| `inventory.maintenance.v1` | inventory | `inventory.maintenance.plan_created`, `plan_updated`, `plan_deleted`, `task_due`, `task_completed` | none yet |
| `inventory.issue.v1` | inventory | `inventory.issue.reported`, `updated`, `status_changed` | none yet |
| `inventory.label.v1` | inventory | `inventory.label.print_requested` | none yet (devices later) |
| `events.event.v1` | events | `events.event.created`, `updated`, `deleted` | events (Google Calendar worker, group `events-gcal`) |

PII inside `members.member.v1` payloads (names, e-mails, phone, birth date, pronouns) is sealed with the
member's data key; `gateway.session.v1` carries only the user ID, IP, user agent and method.

## In progress

| Topic | Producer | Event types | Consumers | Status |
|---|---|---|---|---|
| `borrowing.sheet.v1` | borrowing | `borrowing.sheet.updated`, `submitted`, `approved`, `checked_out`, `items_returned`, `returned`, `cancelled` (see the [borrowing page](../services/borrowing.md)) | inventory (group `inventory-custody`, topic `INVENTORY_CUSTODY_TOPIC`: `checked_out` → `borrowed`, `items_returned` → `available`) | Producer in progress; the inventory consumer runs already |
| `borrowing.person.v1` | borrowing | `borrowing.person.created`, `updated`, `photo_replaced`, `reactivated`, `archived`, `shredded` | none yet | In progress |
| `borrowing.reminder.v1` | borrowing | `borrowing.reminder.due_soon`, `overdue` | none yet (notifications later) | In progress |

Topics of later phases (projects, finance, devices, notifications, search) are listed in `docs/specs/architecture.md`.

## Delivery

- **Producer** (`kafkax.Producer`): acknowledgement from all in-sync replicas; services publish through the
  [outbox](./cqrs.md), except the gateway which publishes asynchronously through a bounded buffer (messages
  are dropped and logged when the buffer is full or Kafka is down, so requests are never blocked).
- **Consumer** (`kafkax.Consumer`): consumer group per service, offsets committed after successful handling.
  A failing record is retried 5 times (500 ms backoff) then sent to `<topic>.dlq`. Handlers skip malformed
  events instead of failing.
- Consumers must be idempotent (at-least-once delivery): e.g. login history uses a unique `event_id`, role
  history ignores duplicates.
