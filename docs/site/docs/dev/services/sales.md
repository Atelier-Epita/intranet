---
title: sales
description: Catalogue, promotions, orders, production items, stock reservation, purchases and margin.
---

# sales

The catalogue and the customer orders. An order produces the quote and invoices in [finance](./finance.md), the
project in [projects](./projects.md), and one production item per unit sold. Nothing is specific to clothing: each
category declares its own attributes.

OpenAPI: [sales](/dev/api/sales). CSV: [products](../csv-formats.md#sales-products). Specification:
`docs/specs/sales.md`.

## Permissions

The catalogue, promotions and orders use global permissions; an order can also be granted per site. Items use project
permissions.

| Action | Permission |
|---|---|
| Read, export categories and products | `sales.product.read` |
| Create; update and bulk edit; delete, restore, see deleted | `sales.product.create`, `update`, `delete` |
| Import products | `sales.product.create` and `sales.product.update` |
| Product files | `sales.asset.read`, `create`, `update`, `delete`, with `sales.product.read` |
| Promotions | `sales.promotion.read`, `create`, `update`, `delete` |
| Read orders, revisions, stock | `sales.order.read` |
| Create; edit; delete a draft | `sales.order.create`, `update`, `delete` |
| Confirm, cancel | `sales.order.confirm`, `sales.order.cancel` |
| Other statuses, receipt, quote, invoice, project, stock and item sync, link or unlink a purchase | `sales.order.update` |
| Read items, tasks, designs, history, progress | `sales.item.read` |
| Notes, groups, designs, manual status | `sales.item.update` |
| Tasks | `sales.item.update_task` |
| Report a failure | `sales.item.report_failure` |
| Print labels | `sales.item.print` |
| Read the dashboard, purchase links, trace and margin | `sales.dashboard.read` |

Quotes, invoices, purchases, projects and stock are handled with the identity of the caller, who also needs the
permission of that service.

## Catalogue

| Object | Rules |
|---|---|
| Category | Up to 30 attributes: `text`, `number`, `enum`, `bool`, `date`, required or not. A change that breaks a product is refused |
| Product | SKU, price in cents, VAT rate, `good`, `service` or `design`, default attributes, task templates |
| Variant | Up to 3 axes and 200 variants, each with its SKU and price difference |
| Bundle | Up to 20 products, no nesting. Each becomes an order line at price 0 |
| Asset | Link to a file, with a role and a default scope |
| Promotion | Percentage or amount, on an order, a line, products or categories; period, minimum, code, exclusive or cumulative |

SKUs, names and codes are free again as soon as the object is deleted. An order keeps a copy of the promotion it
used.

## Orders

`draft → confirmed → in_production → ready → delivered → closed`, or `cancelled` before delivery. Numbers are
`C-<SITE>-<YEAR>-NNNN`.

- **Sourcing** of a line: `resold`, `customer_supplied` (price 0, receipt tracked) or `service_only`.
- **Amendment**: changing a confirmed order needs a reason and keeps the previous version.
- **Invoices**: `full` (what is left), `deposit` (a percentage, before any other invoice) or `delivery` (chosen
  quantities). Discounts and deposits are adjustment lines, so that totals match in finance.
- **Billing twice is impossible**: quantities are reserved on the order before finance is called, and released if it
  fails.
- **State**: the documents of an order follow the finance events.
- **Stock**: a confirmed order reserves its resold items in inventory, consumes them on delivery and releases them on
  cancellation. A shortage opens a need in the project. A failure never blocks the order;
  `POST /v1/sales/orders/{id}/stock/sync` retries.

## Production

`POST /v1/sales/orders/{id}/project` creates the project and the items.

| Object | Rules |
|---|---|
| Item | One per unit, at most 1000 per line and 5000 per order. Code `P-` and 8 characters, resolved by `/q/<code>` |
| Task | From the templates, `per_unit` or `per_order`: `todo`, `in_progress`, `done`, `skipped`, `failed`. The item status follows its tasks |
| Group | Items under one code; a task of the group can be applied to all of them |
| Failure | The item keeps its history and a replacement is opened on the same line, with fresh tasks and, on request, a project need |
| Design | Attaches a file to an order, a line, chosen items, or a mapping of codes |
| Sync | After an amendment: adds the missing items, cancels the extra ones nobody started |
| History | Append-only |

A purchase or need can be linked to an order, a line or an item. The **trace** shows them line by line, and the
**margin** is the net total minus these purchases. Stock used is not valued.

## Events

`sales.<type>.v1`, with IDs, status and counts, never customer data:

| Type | Events |
|---|---|
| `category`, `product`, `asset` | `created`, `updated`, `deleted`, `restored`, `purged` |
| `promotion` | `created`, `updated`, `deleted`, `restored` |
| `order` | `created`, `updated`, `amended`, `confirmed`, `cancelled`, `status_changed`, `received`, `document_added`, `invoice_requested`, `invoice_failed`, `project_created`, `purchase_linked`, `purchase_refreshed`, `purchase_unlinked` |
| `item`, `task`, `design` | `created`, `updated`, `synced`, `grouped`, `ungrouped`, `failed`; `created`, `updated`, `status_changed`; `attached`, `rescoped`, `removed` |
| `label` | `print_requested`, consumed by [devices](./devices.md) |
| `stock` | Reservation steps |

Quotes stored as `accepted` by older versions become `signed` at startup. It consumes `finance.quote.v1` and `finance.invoice.v1`. Every write is audited, with the application of promotions
and the stock steps.

## Data

Database `sales`: `categories`, `products`, `assets`, `promotions`, `orders`, `order_revisions`,
`production_items`, `production_tasks`, `production_events`, `production_designs`, `purchase_links`,
`stock_reservations`, `counters`, `outbox`, `locks`. The job `sales-purge` removes deleted catalogue entries.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `FINANCE_URL`, `PROJECTS_URL`, `INVENTORY_URL` | localhost ports | Services |
| `SALES_PUBLIC_URL` | `https://atelier-maker.fr` | Base of the QR codes |
| `SALES_TIMEZONE` | `Europe/Paris` | Year of the order number |
| `SALES_PURGE_DELAY`, `SALES_PURGE_INTERVAL` | `720h`, `1h` | Purge |
