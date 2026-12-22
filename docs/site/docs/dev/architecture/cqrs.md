---
title: CQRS, event sourcing and outbox
sidebar_label: CQRS and outbox
description: How a write is saved and published, and where reads come from.
---

# CQRS, lightweight event sourcing and outbox

## Writes

A command loads the current state, validates, then commits **one MongoDB transaction** with:

1. the new events in the `events` collection. The unique index on (`aggregate_id`, `version`) detects concurrent
   writes: 409 `concurrent_modification`;
2. the new state document, which queries read;
3. the events and the audit records in the `outbox` collection.

```mermaid
sequenceDiagram
  participant H as Command
  participant DB as MongoDB
  participant R as Relay (one replica)
  participant K as Kafka
  H->>DB: transaction: events, state, outbox
  loop every 250 ms, under a lease
    R->>DB: read the next messages in order
    R->>K: publish, wait for every in-sync replica
    R->>DB: delete the published messages
  end
```

| Kind of data | Library |
|---|---|
| Event-sourced aggregates (members, items, events, projects…) | `pkg/eventstore` |
| Versioned documents without event log (finance, sales, settings…) | `pkg/docstore`: state, events and audit record in one transaction |

The topic comes from the event type: `members.member.created` goes to `members.member.v1`. Audit records go to
`audit.records.v1`.

## Reads

- Queries use the state documents, with an index for every path. They read from secondaries, except right after a
  write.
- Views that need another service are projections built from Kafka events, such as the role history of members.

## Background jobs

Every service with a database runs its relay and its periodic jobs on all replicas, and `pkg/lease` lets one of
them work at a time. A few user actions use a lease too:

| Lease | Protects |
|---|---|
| `borrowing-checkout` | Approval of a sheet: two sheets never take the same item |
| `devices-stock-<id>` | Stock consumption of one job or print, posted once |
| `bank-sync-connection-<id>` | Synchronisation of one bank connection |
