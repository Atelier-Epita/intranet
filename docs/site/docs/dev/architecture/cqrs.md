---
title: CQRS, event sourcing and outbox
sidebar_label: CQRS and outbox
description: Write path with lightweight event sourcing, transactional outbox and relay, read path.
---

# CQRS, lightweight event sourcing and outbox

## Write side

A command handler loads the aggregate current state, validates, produces domain events, then commits through
`eventstore.Store.Save` in **one MongoDB transaction**:

1. append the events to the `events` collection (`aggregate_type`, `aggregate_id`, `version`, `type`, `data`,
   `meta`, `occurred_at`); a unique index on (`aggregate_id`, `version`) gives optimistic concurrency
   (`ErrConcurrency` → HTTP 409 `concurrent_modification`);
2. replace the current-state document (it acts as snapshot and is what queries read);
3. insert the events and the audit records into the `outbox` collection.

```mermaid
sequenceDiagram
  participant H as Command handler
  participant DB as MongoDB (transaction)
  participant R as Outbox relay (leader)
  participant K as Kafka
  H->>DB: insert events (aggregate_id, version)
  H->>DB: replace current-state document
  H->>DB: insert outbox messages (events + audit records)
  loop every 250 ms while holding the lease
    R->>DB: read next batch in insertion order
    R->>K: publish (acks from all ISR)
    R->>DB: delete published batch
  end
```

Configuration-like data (statuses, training types, mandates, terms, settings, login history) uses plain CRUD
in a transaction that also writes audit records to the outbox (`store.Tx` / `store.Audited`).

## Outbox relay

`outbox.NewRelay` runs in every writing service. Only the replica holding the relay **lease** publishes, so
order is preserved; it polls the `outbox` collection every 250 ms, publishes with `kafkax.Producer` and deletes
what was acknowledged. The topic of an event is derived from its type (`outbox.TopicOf`: `members.member.created`
→ `members.member.v1`); audit records go to `audit.records.v1`.

:::note
`docs/specs/architecture.md` describes the relay as a change stream with resume token; the implementation
polls the outbox collection under a lease.
:::

## Read side

- Simple reads use current-state documents with an index for every query path, read preference
  `secondaryPreferred` (`mongox.Connect`) except read-after-write paths (`mongox.Primary`).
- Cross-aggregate or cross-service views are projections built from Kafka events (e.g. the role history in
  members, login history in authz), rebuildable by replay.

## Soft delete and background jobs

- Soft delete uses `deleted_at` / `purge_at` fields; queries use `mongox.NotDeleted`.
- Periodic jobs that must run once (member purge, membership renewal) use `pkg/lease` so that a single replica
  runs them.
