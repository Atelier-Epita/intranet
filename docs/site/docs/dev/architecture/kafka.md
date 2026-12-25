---
title: Kafka topics
description: Topics with their producers, event types and consumers, and the delivery guarantees.
---

# Kafka topics

A topic is named `<service>.<aggregate>.v1` and carries [CloudEvents](./communication.md#event-envelope) keyed by
aggregate ID. `audit.records.v1` is the exception: plain `audit.Record` JSON keyed by actor.

## Topics

| Topic | Events | Consumers |
|---|---|---|
| `audit.records.v1` | Audit records of every service | audit |
| `gateway.session.v1` | `created`, `failed`, `ended` | authz, members |
| `authz.role.v1` | `created`, `updated`, `grants_replaced`, `deleted` | projects, discord |
| `authz.assignment.v1` | `created`, `removed` | members, projects, discord |
| `authz.apikey.v1` | `created`, `rotated`, `revoked`, `suspended`, `resumed` | gateway |
| `members.member.v1` | `created`, `updated`, `status_changed`, `deleted`, `restored`, `erased` | authz, files, events, borrowing, projects, notifications, search, devices, discord |
| `members.training.v1` | `type_created`, `type_updated`, `type_deleted`, `validated`, `revoked` | none |
| `files.file.v1` | `uploaded`, `deleted` | none |
| `inventory.item.v1` | `created`, `updated`, `moved`, `status_changed`, `deleted`, `restored`, `purged` | search |
| `inventory.location.v1` | `created`, `updated`, `moved`, `deleted` | search |
| `members.document.v1` | `created`, `updated`, `published`, `signed` | notifications |
| `inventory.stock.v1` | `moved`, `low`, `reserved`, `released` | notifications |
| `inventory.maintenance.v1` | `plan_created`, `plan_updated`, `plan_deleted`, `task_due`, `task_completed` | notifications |
| `inventory.issue.v1` | `reported`, `updated`, `status_changed` | notifications |
| `inventory.label.v1` | `print_requested` | devices |
| `events.event.v1` | `created`, `updated`, `deleted` | events (Google Calendar), notifications, search, discord |
| `borrowing.sheet.v1` | `created`, `updated`, `signature_requested`, `signature_declined`, `submitted`, `approved`, `checked_out`, `items_returned`, `returned`, `cancelled` | inventory, notifications, search |
| `borrowing.person.v1` | `created`, `updated`, `photo_replaced`, `reactivated`, `archived`, `shredded` | none |
| `borrowing.reminder.v1` | `due_soon`, `overdue` | notifications |
| `projects.project.v1` | `created`, `updated`, `status_changed`, `member_added`, `member_removed`, `deleted` | notifications, search |
| `projects.production.v1` | `updated` | sales |
| `projects.label.v1` | `print_requested` | devices |
| `projects.item.v1` | `created`, `updated`, `status_changed`, `synced`, `grouped`, `ungrouped`, `failed` | none |
| `projects.task.v1` | `created`, `updated`, `status_changed` | none |
| `projects.design.v1` | `attached`, `rescoped`, `removed` | none |
| `projects.preset.v1` | `created`, `updated`, `deleted` | none |
| `finance.customer.v1`, `finance.supplier.v1` | `created`, `updated`, `deleted` | search |
| `finance.quote.v1` | `created`, `updated`, `status_changed`, `converted`, `deleted` | sales, search |
| `finance.invoice.v1` | `created`, `updated`, `deleted`, `issued`, `credited`, `payment_applied`, `archived` | sales, notifications, search |
| `finance.payment.v1` | `recorded` | none |
| `finance.purchase.v1` | `requested`, `updated`, `approved`, `refused`, `ordered`, `received`, `invoiced`, `paid`, `cancelled` | inventory, notifications, search |
| `finance.expense.v1` | `created`, `updated`, `deleted`, `submitted`, `approved`, `refused`, `reimbursed` | notifications |
| `finance.budget.v1` | `created`, `updated`, `deleted` | none |
| `bank.connection.v1` | `created`, `authorized`, `consent_expiring`, `consent_expired`, `deleted` | notifications |
| `bank.transaction.v1` | `imported` | finance |
| `sales.order.v1` | See [sales](../services/sales.md#events) | projects |
| `sales.<type>.v1` (`category`, `product`, `asset`, `promotion`, `stock`) | See [sales](../services/sales.md#events) | none |
| `signatures.envelope.v1` | `created`, `signed`, `completed`, `rejected`, `cancelled` | borrowing, finance, members |
| `devices.device.v1` | `registered`, `updated`, `status_changed`, `credentials_rotated`, `deleted` | none |
| `devices.job.v1` | `queued`, `done`, `failed`, `cancelled` | none |
| `devices.print.v1` | `recorded`, `attributed` | none |
| `notifications.broadcast.v1` | `created` | notifications |
| `notifications.delivery.v1` | `failed` | none |

## Consumer groups

| Service | Group | Use |
|---|---|---|
| gateway | `gateway` | Drop cached API keys |
| authz | `authz` | Login history; suspend, resume or revoke the access of a member |
| members | `members`, `members-login`, `members-signing`, `members-documents` | Role history; profile at first login; signature result; pending signatures of an erased member |
| audit | `audit` | Write to immudb |
| files | `files` | Delete the files of an erased member |
| inventory | `inventory-custody`, `inventory-purchases` | Item status from sheets; stock from purchase receipts |
| events | `events-gcal`, `events-erasure` | Google Calendar; calendar token and invitations of a member |
| borrowing | `borrowing-erasure`, `borrowing-signing` | Member erasure; signature result |
| projects | `projects-sync` | Members of a project; status and revision of the order it produces |
| sales | `sales-finance` | State of the quotes and invoices of an order; progress of its production |
| finance | `finance-bank` | Match bank transactions |
| notifications | `notifications-sources` | Turn events into notifications |
| search | `search-indexer` | Refresh the index |
| devices | `devices` | Label jobs; member erasure |
| discord | `discord-events`, `discord-roles`, `discord-members` | Scheduled events, roles, unlinking |

## Delivery

- Producers wait for every in-sync replica. Services publish through the [outbox](./cqrs.md), so an event is never
  lost. The gateway publishes from a bounded memory buffer and drops with a log line when it is full.
- Delivery is at least once: consumers are idempotent. A failing record is retried 5 times, then goes to
  `<topic>.dlq`. A malformed event is logged and skipped.
- Personal data in `members.member.v1`, `borrowing.person.v1`, `finance.customer.v1` and `finance.supplier.v1` is
  sealed.
- Topics are created automatically in the local stack.
