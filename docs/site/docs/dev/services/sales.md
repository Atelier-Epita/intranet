---
title: sales
description: Catalogue tree, options, personalisation, promotions, orders, stock reservation, purchases and margin.
---

# sales

The catalogue and the customer orders. An order produces the quote and invoices in [finance](./finance.md) and the
project in [projects](./projects.md), which follows the production. Nothing is specific to clothing: categories declare
their own attributes, options and personalisation.

OpenAPI: [sales](/dev/api/sales). CSV: [products](../csv-formats.md#sales-products). Specification:
`docs/specs/sales.md`.

## Permissions

They are global, except on orders and on the dashboard, which can be granted per site. Production uses the
[permissions of projects](./projects.md#permissions).

| Action | Permission |
|---|---|
| Read, export categories and products | `sales.product.read` |
| Create; update, bulk edit and arrange the tree; delete, restore, see deleted | `sales.product.create`, `update`, `delete` |
| Import products | `sales.product.create` and `sales.product.update` |
| Product files | `sales.asset.read`, `create`, `update`, `delete`, with `sales.product.read` |
| Promotions | `sales.promotion.read`, `create`, `update`, `delete` |
| Read orders, revisions, stock, production plan | `sales.order.read` |
| List the orders one created (`/v1/sales/me/orders`) | Signed-in user, never an API key; nothing about the customer |
| Create; edit; delete a draft | `sales.order.create`, `update`, `delete` |
| Confirm, cancel | `sales.order.confirm`, `sales.order.cancel` |
| Other statuses, receipt, quote, invoice, project, stock sync, link or unlink a purchase | `sales.order.update` |
| Files of an order | `sales.order.read`, or `projects.item.read` on its project; `sales.order.update` to write |
| Read the dashboard, purchase links, trace and margin | `sales.dashboard.read`, on the site of the order |

Quotes, invoices, purchases, projects and stock are handled with the identity of the caller, who also needs the
permission of that service.

## Catalogue

| Object | Rules |
|---|---|
| Category | In a tree of 6 levels at most. Up to 30 attributes: `text`, `number`, `enum`, `bool`, `date`, required or not. A change that breaks a product is refused |
| Option group | A category whose products, and those of its descendants, can be sold as options; required or not, with a maximum per line. Up to 30 on a category or a product. A required group cannot cover a category it applies to (422 `self_required`) |
| Personalisation field | `text` (500 characters by default, 2000 at most), `file` or `image` (1 file by default, 10 at most), required or not. Up to 20 on a category or a product |
| Product | SKU, price in cents, VAT rate, `good`, `service` or `design`, default attributes, task templates |
| Variant | A combination of up to 3 axes, 400 per product, each with its SKU and, if needed, its cost, price rule and stock item. A combination without a variant does not exist |
| Bundle | Up to 20 products, no nesting. Each becomes an order line at price 0 |
| Asset | Link to a file, with a role and a default scope |
| Promotion | Percentage or amount, on an order, a line, products or categories; period, minimum, code, exclusive or cumulative |

- **Inheritance**: a product gets the attributes, fields and option groups of all its categories. The closest definition
  of a key or group wins, its own last. `GET …/categories/{id}/effective` and `…/products/{id}/configuration` give the
  result.
- **Defaults** of a category (type, unit, VAT, sourcing, tasks, VAT on purchases, price rule) prefill new products. Only
  the price rule also applies to the existing products set to `inherit`.
- **Axes**: `variant` attributes are the axes of new products. `attribute_options` replaces the choices of an enum on one
  product.
- **Price**: `pricing` is `fixed`, `amount` or `percent` on top of the cost, or `inherit`. It is resolved from the
  variant, then the product, then its closest category with a rule, each time a product is read. Order lines keep the
  price they were saved with.
- **Cost**: supplier price excluding VAT, plus `cost_vat_rate_bp` when this VAT is not recovered. Computed fields are
  `price_cents` and `full_cost_cents`.
- **Files** can name the variants they show with `values`, all axes or only some.
- **Arrange**: `POST /v1/sales/catalogue/arrange` moves up to 500 categories and products, all or none.
- **Order of siblings**: `position` is kept when absent. New entries, and those changing parent, go last.
- A category with subcategories, or used as an option group, cannot be deleted.

SKUs, names and codes are free again as soon as the object is deleted. An order keeps a copy of the promotion it
used.

## Orders

`draft → confirmed → in_production → ready → delivered → closed`, or `cancelled` before delivery. Numbers are
`C-<SITE>-<YEAR>-NNNN`.

- **Sourcing** of a line: `resold`, `customer_supplied` (price 0, receipt tracked) or `service_only`.
- **Options** of a line: products accepted by its option groups, 4 levels deep, with their own price, VAT and discount.
  Their quantity is given per unit of the parent. The order returns every line in a flat list with `parent_line_id`,
  400 at most.
- **Personalisation** keeps the label, text, and name, type and SHA-256 of the files. Files belong to the order,
  so it is saved before they are added, 200 different ones at most. A new file must be readable by the caller.
- **Checks**: the maximum of a group always applies; required options and fields are checked on confirmation. A required
  group is ignored where the line can have no option.
- **Amendment**: changing a confirmed order needs a reason and keeps the previous version. The lines it adds or changes
  are checked like on confirmation.
- **Invoices**: `full` (what is left), `deposit` (a percentage, before any other invoice) or `delivery` (chosen
  quantities of root lines; options and components follow in proportion). An option added after its line was fully
  invoiced is only billed by `full`. Discounts and deposits are adjustment lines, so that totals match in finance;
  "Arrondi" corrects the rounding of a discount.
- **Billing twice is impossible**: quantities are reserved on the order before finance is called, and released if it
  fails.
- **State**: the documents of an order follow the finance events.
- **Stock**: a confirmed order reserves its resold items in inventory, consumes them on delivery and releases them on
  cancellation. A shortage opens a need in the project. A failure never blocks the order;
  `POST /v1/sales/orders/{id}/stock/sync` retries.

## Production

`POST /v1/sales/orders/{id}/project` creates the project of a confirmed order, with a chosen preset or the default sales
one, in the name of the caller. The [project](./projects.md#production) reads `GET /v1/sales/orders/{id}/plan`, creates
the items and owns them from then on. If this fails, the project is removed.

An option sold in a measured unit (cm, g…), and what is below it, is one item per unit of its parent, with the quantity
in its name: "Fil doré (500 cm)".

- `production` on the order mirrors the progress sent by the project. It is read-only.
- An order `in_production` moves to `ready` at 100 % with `blocked` (failures without replacement) and `open_tasks`
  (unfinished tasks of the order and of groups) at 0, and back when this is no longer true. No other status follows it.
  The status can still be changed by hand.

A purchase can be linked to an order, a line or an item, 200 per order. The **trace** shows them line by line; without
the right to read the project, it leaves the items out (`items_hidden`). The **margin** is the net total minus these
purchases. Stock used is not valued.

## Events

`sales.<type>.v1`, with IDs, status and counts, never customer data:

| Type | Events |
|---|---|
| `category`, `product`, `asset` | `created`, `updated`, `deleted`, `restored`, `purged` |
| `promotion` | `created`, `updated`, `deleted`, `restored` |
| `order` | `created`, `updated`, `amended`, `confirmed`, `cancelled`, `status_changed`, `received`, `document_added`, `documents_updated`, `invoice_requested`, `invoice_failed`, `project_created`, `purchase_linked`, `purchase_refreshed`, `purchase_unlinked` |
| `stock` | Reservation steps |

Quotes stored as `accepted` by older versions become `signed` at startup. It consumes `finance.quote.v1`,
`finance.invoice.v1` and `projects.production.v1`. Every write is audited, with the application of promotions and the
stock steps.

## Data

Database `sales`: `categories`, `products`, `assets`, `promotions`, `orders`, `order_revisions`, `purchase_links`,
`stock_reservations`, `counters`, `outbox`, `locks`. The `production_*` collections are read-only: they feed the
[import of projects](./projects.md#import-from-sales) through `GET /internal/v1/production/legacy`. The job
`sales-purge` removes deleted catalogue entries.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `FINANCE_URL`, `PROJECTS_URL`, `INVENTORY_URL`, `FILES_URL` | localhost ports | Services |
| `SALES_TIMEZONE` | `Europe/Paris` | Year of the order number |
| `SALES_PURGE_DELAY`, `SALES_PURGE_INTERVAL` | `720h`, `1h` | Purge |
