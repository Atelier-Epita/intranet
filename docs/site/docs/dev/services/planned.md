---
title: Planned services
sidebar_label: Planned services
description: Services described in the specs but not started yet - projects, finance, bank-sync, notifications, search, devices.
---

# Planned services

:::info Not started
None of these services has code yet. This page summarises what the specs (`docs/specs/architecture.md`,
`features.md`, `security.md`, `project.md`) and the permission catalogue (`pkg/catalog`) already say about them.
Phases follow the delivery order of `project.md`. Topics follow the `<service>.<aggregate>.v1` convention
([Kafka](../architecture/kafka.md)); exact topic names are not defined yet unless quoted below.
:::

| Service | Phase | Summary |
|---|---|---|
| [projects](#projects) | 4 | Projects, project roles and API keys, needs, products, costs, files |
| [finance](#finance) | 5 | Customers, suppliers, quotes, invoices, credit notes, purchases, expenses, budgets, FEC |
| [bank-sync](#bank-sync) | 5 | Read-only bank synchronisation and payment matching |
| [devices](#devices) | 6 | Device registry, label printing, Moonraker, Cricut / embroidery libraries |
| [search](#search) | 7 | OpenSearch indexing from Kafka, permission-filtered fuzzy search |
| [notifications](#notifications) | 7 (enrichment) | In-app center, e-mail, Discord and signed webhooks, preferences |

## projects

- **Role**: most activity is organised around projects (an order becomes a project). Anyone can create a project.
  Lifecycle `brouillon → devis → en cours → livré → facturé → clos`; needs (materials, tools, consumables), list of
  products to make, cost tracking (consumables used, purchases, linked invoices), file storage, optional customer
  link, project roles and project API keys. No deadlines, no time tracking.
- **Authorization**: projects are nodes of the resource hierarchy (`atl:projects:<site>:project/<id>`), already
  used as parents by inventory and events. Project roles only receive `project`-scoped permissions on their own
  project (see [authorization](../architecture/authorization.md)). Catalogue: `projects.project.*`,
  `projects.project.read_all` (elevated), `projects.project.manage_roles`, `projects.apikey.manage`,
  `projects.file.read` / `projects.file.write` (used by [files](./files.md) for project-owned files).
- **Planned dependencies**: authz, inventory (needs, consumables cost: inventory already exposes
  `GET /v1/inventory/projects/:id/costs`), events, files, finance.

## finance

- **Role**: replaces the "Abby" app. Customers (companies, individuals, EPITA), suppliers, quotes, invoices and
  credit notes integrated with projects; VAT per line; French invoicing rules (gap-free numbering, no edit after
  issuance, 10-year archiving, Factur-X PDF from day one, adapter for an approved e-invoicing platform later);
  purchase requests, orders and receipts linked to inventory and projects; expense claims; budgets per site /
  project; FEC export. No payment integration, no HR, no dues, no reporting module.
- **Authorization**: project members only see the quotes / invoices / purchase requests of their project; project
  spending needs approval by a holder of the matching global permission. Catalogue: `finance.customer.*`,
  `finance.supplier.*`, `finance.quote.*`, `finance.invoice.*`, `finance.invoice.issue`, `finance.purchase.request`
  / `read` / `approve`, `finance.expense.submit` / `approve`, `finance.budget.manage`, `finance.account.read` /
  `manage`, `finance.export.run` (most sensitive, step-up may apply).
- **Planned dependencies**: authz, projects, inventory (receipts → stock increases), files, bank-sync.

## bank-sync

- **Role**: split out of finance. Read-only synchronisation of the association bank accounts per site (Wise API,
  PSD2 aggregator for LCL behind a `BankProvider` abstraction), consent renewal, automatic payment matching
  (transfers, SumUp payouts).
- **Planned outputs**: consent expiry notifications to treasurers; matched payments for finance.
- **Planned dependencies**: bank providers (external), finance, notifications. Access governed by
  `finance.account.read` / `finance.account.manage`.

## notifications

- **Role**: in-app notification center, e-mail, Discord webhooks and signed generic webhooks; users configure their
  preferences and webhooks themselves. No browser push. Monitoring alerts (Alertmanager) follow the same scheme and
  also go to an alert mailing list (env var).
- **Planned inputs** (examples from the specs): borrowing due / overdue (`borrowing.reminder.v1`), low stock
  (`inventory.stock.v1` `low`), new event (`events.event.v1`), maintenance due (`inventory.maintenance.v1`
  `task_due`), issue reported (`inventory.issue.v1`), approvals requested / granted, invoice paid, bank consent
  expiring, training expiring, alerts.
- **Catalogue**: `notifications.webhook.manage`, `notifications.broadcast.send`.
- **Planned dependencies**: Kafka, SMTP, Discord.

## search

- **Role**: main search bar with fuzzy search across every resource the user may access (results menu), fed by
  indexing Kafka events into OpenSearch; results filtered by permissions through authz. Narrowed search bars only filter
  the list below them (inventory already does it with its `search_terms` index).
- **Planned dependencies**: OpenSearch (already available locally with the `search` compose profile, see
  [quick start](../quick-start.md)), Kafka (every domain topic), authz.

## devices

- **Role**: generic device registry (Raspberry Pis) with API keys, label printing (mock driver for now), Moonraker
  (Mainsail) sync for 3D printers (status, print history, filament consumption, manual attribution to a user or
  project), Cricut design library (SVG) with job and consumable logging, embroidery machine library limited to the
  current project designs (theoretical design only).
- **Planned inputs**: `inventory.label.v1` `print_requested` (already published by inventory).
- **Constraints**: devices only use the public HTTP API with API keys; Kafka stays internal.
- **Catalogue**: `devices.device.*`, `devices.job.submit`, `devices.file.manage`.
- **Planned dependencies**: authz, inventory (labels), projects (design libraries, print attribution).
