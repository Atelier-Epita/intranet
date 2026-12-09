---
title: sales
description: Sales catalogue, promotions and customer orders — quotes and invoices generated in finance.
---

# sales

**Status**: in progress (`services/sales`, specs: `docs/specs/sales.md`). Delivery steps 1 (skeleton, catalogue,
attribute schemas, assets), 2 (promotions, orders, quote and invoice generation) and 3 (project creation, production
items, tasks, groups, barcodes and labels) and 4 (failures and replacements, designs in bulk, purchasing trace and
margin) and 5 (manager dashboard, web screens) are implemented: the five delivery steps are done, followed by the stock reservation. Runs in the `apps`
profile of `docker-compose.yml` on port 8095 and is reached through the gateway route `/v1/sales`. Web screens:
`/app/sales` (products, with the form, variants, bundle contents, task templates, files, bulk actions and CSV
import / export), `/app/sales/categories` (attribute schema editor), `/app/sales/dashboard` (manager dashboard), `/app/sales/orders` (list, editor and detail
with the workflow actions) and `/app/sales/promotions`; code in `web/src/features/sales`.

**Role**: the generic catalogue of what the makerspace sells (embroidered clothing, 3D-printed parts, designs,
services). Nothing is clothing-specific: each category declares typed attributes, products carry default values,
variants and files. The catalogue is the entry point of the sales flow `catalogue → order → quote / invoice /
project`.

**Limits**: no stock of its own: the supplier and inventory links are references, checked for format only, and
the stock of resold lines is reserved in [inventory](./inventory.md) (see Stock reservation); files are stored by [files](./files.md); quotes, invoices and credit notes live in
[finance](./finance.md), sales only creates them and mirrors their state.

## Model

- **Category**: `name` (unique, case and accent insensitive), `description`, `attributes` (≤ 30), versioned, soft
  delete. An **attribute** has a `key` (`[a-z][a-z0-9_]{0,39}`), a `label`, a `type` (`text`, `number`, `enum`,
  `bool`, `date`), `required` and `options` (enum only). Values are strings: number with a dot, `true` / `false`,
  `YYYY-MM-DD`, or one of the options.
- **Product**: `sku` (upper-cased, unique with the variant SKUs among live products), `name`, `description`,
  `kind` (`good` \| `service` \| `design`), `unit`, `price_cents`, `vat_rate_bp` (finance rates), optional
  `cost_cents`, `active`, `category_id`, `supplier_id` + `supplier_ref` (resold items), `inventory_item_id`,
  `attributes` (default values, incomplete allowed: required attributes are enforced on order lines),
  `variant_axes` (≤ 3 schema keys, not also in `attributes`), `variants` (≤ 200: `sku`, one value per axis,
  `price_delta_cents`, `inventory_item_id`, `active`; unique combinations), `components` (bundle, ≤ 20:
  `product_id`, optional `variant_sku`, `quantity`), `tasks` (task templates: `name`, `mode` `per_order` \|
  `per_unit`, `description`).
- **Bundle rules**: components are live, non-bundle products (no nesting); a bundle has no variants; a component
  cannot become a bundle (`used_in_bundle`); a product in a live bundle cannot be deleted (`product_in_bundle`). At
  order creation each component becomes its own order line (price 0 under its bundle header line).
- **Schema changes**: updating a category re-validates its live products (up to 2000) and refuses a change that
  would make one invalid (409 `schema_breaks_products`, the SKUs are listed). A category used by live products
  cannot be deleted (409 `category_in_use`).
- **Asset**: link from a product to a file of the files service: `file_id`, `name`, `role` (`design`,
  `quote_text`, `reference`, `other`), `scope` (`order`, `line`, `unit`; the default scope given on order lines),
  `notes`; ≤ 100 per product. Deleting an asset only removes the link. The web app uploads the file with the
  product ARN as owner (`files` then checks `sales.product.update`), then creates the asset; embroidery
  (`dst`, `pes`, `jef`, `exp`) and 3D (`stl`, `obj`, `3mf`, `step`) formats are accepted.
- **Search**: normalised token index (`search_terms`) on the name, SKUs and supplier reference; `q` requires every
  word to prefix-match a term.

Documents are plain versioned documents (no event store): every write runs in one MongoDB transaction that checks
the version (409 `concurrent_modification`), writes the document and enqueues the event and audit record in the
outbox. Unique keys are enforced by partial unique indexes on `name_key` and the multikey `sku_keys`, cleared on
soft delete so that names and SKUs are released at once.


### Promotions

Global, versioned, soft-deleted documents (`promotions`): `name`, `description`, optional `code` (upper-cased,
`[A-Z0-9][A-Z0-9_-]{1,39}`, unique among live promotions through the partial index on `code_key`, freed on
delete), `kind` (`percent` in basis points, `fixed` in cents), `scope` (`order`, `line`, `product`, `category`
with `product_ids` / `category_ids`), `starts_on` / `ends_on`, `min_order_cents`, `stacking` (`exclusive` \|
`cumulative`) and `active`. `promotion.Apply` computes the discount of one promotion on the pre-discount line
bases and allocates it to the covered lines by largest remainder, so allocations always add up to the discount.
An exclusive promotion cannot be combined with another one on the same order (`exclusive` field error, 422); cumulative ones apply in order, each on what the previous ones left of every covered line. Orders keep an `Applied` snapshot (rule, total, allocations per line) so later edits or deletion of
the promotion never change an order; the snapshot is refreshed whenever the order is repriced.

### Orders

One document per order in `orders`, owned by a site (`atl:sales:<site>:order/<id>`, authz parent
`atl:settings:<site>:site/<site>`; the site is fixed at creation). The number `C-<SITE>-<YEAR>-NNNN` comes from
an atomic counter (`counters`) inside the creation transaction, the year being taken in `SALES_TIMEZONE`
(default `Europe/Paris`). Money follows finance: cents, quantities as integers, VAT rates in basis points;
`pricing` is pure (rounding half up, `Allocate` / `Prorate` by largest remainder, VAT computed once per rate on
the sum of line bases).

- **Lines** are built from the catalogue (`order.builder`): price, VAT, unit, SKU and description default to the
  product or the chosen variant (`price_delta_cents`), required attributes are enforced, `details` summarises the
  variant and attributes. A bundle yields a header line (the bundle price) followed by one line per component
  (`parent_line_id`, `per_parent`, price 0, quantity = bundle quantity × `per_parent`). `sourcing`:
  `resold`, `customer_supplied` (price forced to 0, `received_quantity` tracked by the receipt endpoint) or
  `service_only`. Existing lines are kept by `id` on update.
- **Workflow**: `draft → confirmed → in_production → ready → delivered → closed`, `cancelled` allowed before
  delivery (`CanMove`). Confirming needs `sales.order.confirm`, cancelling `sales.order.cancel`, other moves
  `sales.order.update`. Closed and cancelled orders are locked (`order_locked`).
- **Amendments**: updating a draft rewrites it. Updating a confirmed or later order needs a `reason`
  (`reason_required`), snapshots the previous state in `order_revisions` and bumps `revision`; documents record
  the revision they were generated from.
- **Documents**: `documents` lists the quotes, invoices and credit notes of the order (`Key` local, `ID` the
  finance document). They are created in finance by `financeclient` with the caller's token (finance checks
  its own permissions), carrying `order_id`. Adjustment lines (`kind: "adjustment"`, negative quantity,
  positive price) carry discounts and deposit deductions so that finance totals match the order.
- **Invoices** (`order.InvoiceRequest`): `full` bills what is left; `deposit` bills `deposit_bp` of the net
  amount per VAT rate (only before any other invoice, total deposits at most 100 %); `delivery` bills chosen
  line quantities. Discounts are prorated on the billed share; live deposits are deducted proportionally, and
  fully on the final invoice. Billed quantities are **reserved on the order first** (a `pending` document,
  `mutate` retries concurrent modifications), then finance is called; on failure the reservation is released
  (`finance_rejected` 409 with the finance `fields`, 503 when finance is unreachable), on success it is
  confirmed. Deleting a draft invoice in finance releases its quantities.
- **Mirror** (`consumer`, group `sales-finance`, topics `finance.quote.v1` and `finance.invoice.v1`): events
  carrying an `order_id` update the number, status and payments of the matching document (`order.Sync`); a quote
  converted in finance becomes a document of mode `quote`, billing what is left.
- **Capabilities**: the API adds `capabilities` and `next_status` to every order (one authz `Lookup` per
  permission, never stored). List results are filtered by the caller's `sales.order.read` scope (all, sites or
  single orders).

### Production

`internal/production` turns a confirmed order into work. All of it is stored in the sales database (the
projects service only receives the project): `production_items`, `production_tasks` and `production_events`.

- **Project creation** (`Service.CreateProject`, `POST /orders/{id}/project`): `projectsclient` creates the
  project with the caller's token (projects applies its own permissions and stores the new, immutable
  `order_id`), then one transaction stores `order.project_id`, the items, the tasks, the history, the outbox
  events and the audit record. A `confirmed` order moves to `in_production`. The plan is computed before the
  project is created so that an invalid order (too many units) leaves nothing behind; when the items cannot be
  stored (code collisions are retried three times) the project is removed again, best effort.
- **Items** (`Build`, pure and unit-tested): one `unit` item per unit of every catalogue line that is a good or
  has task templates, except bundle headers (their components are produced). Quantities are whole units: at
  most 1000 per line and 5000 items per order. An item copies the attribute values of its line and keeps its
  rank (`index` / `count`). **Codes** are `P-` plus eight Crockford base32 symbols (40 random bits, unique
  index, `NormalizeCode` accepts case and `0/O`, `1/I/L` confusions) and never collide with inventory codes
  (`A-`). The QR code of a label encodes `<SALES_PUBLIC_URL>/q/<code>`, which the web route `/q/$code` resolves.
- **Tasks**: `per_unit` templates give one task per item, `per_order` templates one task per order and product
  (no `item_id`, deduplicated by `OrderTaskKey`). The task `text` starts with the template description and
  holds, for instance, the text of an individual quote; assets and assignee are editable. Statuses: `todo`,
  `in_progress`, `done`, `skipped`, `failed` (only set by the failure report). The item status is
  derived (`Derive`): `done` when every task is done or skipped, `in_progress` as soon as one started; an item
  without tasks is set by hand. All status writes are one transaction that also refreshes the item and its
  group, so readers never see an item that disagrees with its tasks.
- **Groups** (`Service.Group`): a `group` item with its own code and tasks, `parent_id` set on its children
  (one level only). A group without tasks follows its children. `SetStatus(..., cascade)` on a group task also
  sets the same-named task of every live child, which is how a whole batch is acted on in one scan. `Ungroup`
  detaches a child, or disbands a group (its tasks are deleted, the history stays).
- **Sync** (`Service.Sync`, after an amendment): adds the items and tasks of new units and cancels surplus units
  nobody started (the last ones first); started ones stay and are counted in `kept`.
- **History**: every write appends `production_events` (`created`, `grouped`, `ungrouped`, `status`,
  `task_status`, `task_update`, `task_added`, `cancelled`, `notes`, `failed`, `design`) with the actor and a small string detail, in
  the same transaction; there is no update or delete path.
- **Labels** (`pkg/label`, shared with inventory): `GET /items/{id}/label.svg` renders the code, the name with
  its rank (`Hoodie 2/20`), the order number and the attribute values; `POST /orders/{id}/labels` publishes one
  `sales.label.print_requested` per item (default: groups and ungrouped units only). The devices service
  consumes `sales.label.v1` like the inventory events, marks the job `source: sales` and renders the SVG from
  sales (service principal) when the agent asks for it.
- **Failures** (`ReportFailure`, `POST /items/{id}/failure`): a unit (not a group) is marked `failed` with the
  reason (and the failed task, marked `failed` too). Nothing else about it changes: it keeps its tasks, history
  and code. By default a **replacement** unit opens in the same transaction: same line, name, rank
  (`index`/`count`), attributes, group and designs, a fresh code, `replaces_id` pointing to the failed unit, and
  fresh copies of its tasks (all `todo`, no assignee). The line quantity does not change: `existing` counts the
  originals only, so a sync neither adds nor cancels anything for a replaced unit, and progress ignores failed
  units. A failed item is no longer live (`Live()`): status, tasks, groups and further failures answer
  `item_inactive`. With `rebuy`, a `product` need for the replacement is added to the project through
  `projectsclient` **after** the commit; when projects refuses, `need_failed` is true and the failure stays.
  The failed child of a group stays attached to it (its history) but no longer counts in the group status.
- **Designs in bulk** (`designs.go`, `design.go`; collection `production_designs`): a `Design` attaches one asset
  to a set of items of an order: `order` (every live unit), `line`, or `items` (a selection, groups allowed);
  a `mapping` of item codes to assets (built from a CSV or file names by the client) creates one design per
  distinct asset. The assets are stored in `asset_ids` of the matched items (`$addToSet`), so the item reads are
  self-contained; several designs, even of the same asset, can coexist. `sync` realigns the items with the
  stored designs of an asset inside the transaction: it adds the asset where a design matches and removes it
  where none does, so promoting to `order`, restricting again or removing a design never drops an asset another
  design still covers. Every attach, rescope and removal is audited and written to the history of the items.
  Units created later by a sync inherit the `order` and `line` designs; replacements copy the failed unit's.
  Asset IDs are not checked against files (the same as task assets).
- **Purchasing trace** (`internal/purchasing`; collection `purchase_links`): a link ties a finance purchase (or a
  project need) to an order, one of its lines or one of its items. Adding a purchase reads it from finance with the
  caller's token (so finance applies its own permission: the requester or a purchase reader), which fixes its
  title, status and net amount; `refresh` reads it again once invoiced. `Build` (pure) assembles the trace: per
  line its documents, items (replacements and failed units with their reason) and purchases, those linked to an
  item belonging to its line, the others `unassigned`. `Compute` (pure) gives the margin: revenue is the net
  total of the order, purchases the linked purchases not `rejected` or `cancelled` (needs and those are
  `pending`), margin in cents and basis points, and the rework rate (failed units over units sold, replacements
  excluded). Materials consumed from stock are not valued. Costs are
  restricted to `sales.dashboard.read`.
- **Stock reservation** (`internal/stock`, `internal/inventoryclient`; collection `stock_reservations`, unique
  `order_id` + `line_id`): inventory holds the reservations (key `sales:order/<order>/line/<line>`, atomically with the
  stock); sales keeps one record per resold line linked to an inventory item, with the quantity needed, held and
  missing, the status (`reserved`, `short`, `consumed`, `released`, `failed`) and the need opened. `Plan` (pure) turns
  the order status and lines into steps: confirmed, in production or ready → reserve the lines (a changed item is
  released first), release the lines that are gone; delivered or closed → consume; draft, cancelled or deleted →
  release. `Sync` runs the steps with the caller's token (inventory applies `inventory.stock.reserve`), records
  the outcome, and an unchanged record is not rewritten. An inventory failure is stored as `failed` with its problem
  code and never fails the request that triggered the sync: the API syncs after a status change, an amendment, the
  project creation and the production sync, and `POST /orders/{id}/stock/sync` retries on demand. Once the order has
  a project, each `short` record opens one project need (kind `consumable`, the missing quantity) and links it to the
  line in the purchasing trace; the need is not changed when the stock later arrives. Quantities are in the unit of
  the inventory item (1 sold = 1). Audit `sales.stock.reserve/release/consume/need`, events `sales.stock.*`.
- **Dashboard** (`internal/dashboard`): `GET /v1/sales/dashboard[?site]` for `sales.dashboard.read`. The scope of that
  permission (`Lookup`: all, sites, IDs) bounds the orders read (at most 1000 live orders); the active ones
  (`confirmed`, `in_production`, `ready`) are detailed with one read of their items, tasks, links and latest events,
  and `Build` (pure) computes: orders by status, production progress, late orders (delivery date passed and not
  complete), blocked items (open items with a failed task), failed units and rework rate, workload per assignee
  (open tasks, empty assignee for the unassigned), the 30 latest history events and one row per active order
  (completion, failures, margin from `purchasing.Compute`), late first then by delivery date, at most 100. Nothing is
  stored: the page recomputes every minute. Corrections (add or replace an item, mark failed, reassign) use the
  existing item and task endpoints.
- **Authorization**: `sales.item.read`, `update`, `update_task`, `report_failure` and `print` are **project**
  permissions, checked on `atl:sales:<site>:item/<id>` with the site and the project as parents (tasks use their
  own ID as item ID; order-level checks use the order ID). Participants of a project get `read`, `update_task`,
  `report_failure` and `print` through the default role, managers every project permission. Lists use the
  `sales.item.read` Lookup scope (`all`, sites, projects, IDs); `capabilities` come from one Lookup per permission.

ARNs: global catalogue and promotions (site `*`): `atl:sales:*:category/<id>`, `atl:sales:*:product/<id>`,
`atl:sales:*:asset/<id>`, `atl:sales:*:promotion/<id>`; per site: `atl:sales:<site>:order/<id>` and `atl:sales:<site>:item/<id>`.

## Authorization

| Action | Permission (checked on) |
|---|---|
| Read categories and products, export | `sales.product.read` (`atl:sales:*:product/*`) |
| Create a category or product | `sales.product.create` |
| Update, bulk activate / deactivate / set category | `sales.product.update` |
| Delete, restore, list deleted entries, bulk delete / restore | `sales.product.delete` |
| Import (create or update by SKU) | `sales.product.create` and `sales.product.update` |
| Read, create, update, delete assets | `sales.asset.<action>` (`atl:sales:*:asset/*`) and `sales.product.read` |
| Read, create, update, delete promotions (deleted list, restore: delete) | `sales.promotion.<action>` (`atl:sales:*:promotion/*`) |
| Read an order, list | `sales.order.read` on the order (list: scope lookup) |
| Create, edit, delete (draft), receive, generate quote / invoice, move to production / ready / delivered / closed | `sales.order.create` (on the site) / `update` / `delete` |
| Confirm, cancel | `sales.order.confirm`, `sales.order.cancel` |
| Create the project, sync items | `sales.order.update` (and `projects.project.create`, checked by projects as the caller) |
| Read items, tasks, history, labels, progress | `sales.item.read` (project scope; lists: scope lookup) |
| Notes, groups, manual item status | `sales.item.update` |
| Task status, assignee, text, assets, extra tasks | `sales.item.update_task` |
| Print labels | `sales.item.print` |
| Report a failure | `sales.item.report_failure` |
| List, attach, rescope, remove designs | `sales.item.read` / `sales.item.update` (on the order's production) |
| Link, refresh, unlink purchases | `sales.order.update` on the order |
| Purchase links, trace, margin (costs) | `sales.dashboard.read` (global) |

Catalogue, promotion and order permissions are global (never granted by project roles); order permissions can be
granted per site, through the site parent of the order ARN. The `sales.item.*` permissions are project permissions. Seeded roles: Bureau and Trésorier get every `sales.*` permission, Coordinateur
`sales.product.read`, `sales.asset.read`, `sales.promotion.read`, `sales.order.read` and `sales.item.read`, Lab
Manager `sales.product.read`, `sales.asset.read`, `sales.item.read`, `sales.item.update_task`, `sales.item.print` and
`sales.item.report_failure`. Generating a quote or invoice also needs the matching finance
permission, as the call is made with the caller's identity. Seeding only
creates missing roles: on an existing database add the grants to the roles from the administration screens.

**Files**: upload with owner `atl:sales:*:product/<id>`; the files service derives `sales.product.update`
(write) and `sales.product.read` (read). The sales service is not a files delegate.

## HTTP API

OpenAPI: [API reference](/dev/api/sales) (`services/sales/openapi.yaml`). Lists are cursor paginated.

| Method | Path | Notes |
|---|---|---|
| GET, POST | `/v1/sales/categories` | `deleted=true` lists the trash |
| GET, PUT, DELETE | `/v1/sales/categories/{id}` | |
| POST | `/v1/sales/categories/{id}/restore` | |
| GET, POST | `/v1/sales/products?q&category_id&kind&active&deleted` | |
| POST | `/v1/sales/products/bulk` | `activate`, `deactivate`, `delete`, `restore`, `set_category`; outcome per ID |
| GET | `/v1/sales/products/export.csv` | audited (`sales.product.export`) |
| POST | `/v1/sales/products/import?dry_run` | multipart `file`, see [CSV formats](../csv-formats.md#sales-products) |
| GET, PUT, DELETE | `/v1/sales/products/{id}` | |
| POST | `/v1/sales/products/{id}/restore` | |
| GET, POST | `/v1/sales/products/{id}/assets` | |
| PATCH, DELETE | `/v1/sales/products/{id}/assets/{asset}` | |
| GET, POST | `/v1/sales/promotions?q&active&deleted` | |
| GET, PUT, DELETE | `/v1/sales/promotions/{id}` | |
| POST | `/v1/sales/promotions/{id}/restore` | |
| GET, POST | `/v1/sales/orders?site&status&customer&q` | list filtered by the read scope |
| GET, PUT, DELETE | `/v1/sales/orders/{id}` | PUT amends a confirmed order with `reason`; DELETE drafts only |
| POST | `/v1/sales/orders/{id}/status` | `{status}` |
| POST | `/v1/sales/orders/{id}/quote` | draft quote in finance |
| POST | `/v1/sales/orders/{id}/invoices` | `{mode, deposit_bp, lines, service_date, notes}` |
| POST | `/v1/sales/orders/{id}/lines/{line}/receipt` | customer-supplied goods |
| GET | `/v1/sales/orders/{id}/revisions` | amendment snapshots |
| POST | `/v1/sales/orders/{id}/project` | project and production items of a confirmed order |
| POST | `/v1/sales/orders/{id}/production/sync` | align the items after an amendment |
| POST | `/v1/sales/orders/{id}/groups` | `{name, item_ids}` |
| POST | `/v1/sales/orders/{id}/labels` | `{item_ids, template, copies, printer_id}`, 202 |
| GET, POST | `/v1/sales/orders/{id}/designs` | list; attach `{asset_id, scope, line_id, item_ids}` or `{mapping: [{code, asset_id}]}` |
| PATCH, DELETE | `/v1/sales/designs/{id}` | promote or restrict `{scope, line_id, item_ids}`; remove |
| POST | `/v1/sales/items/{id}/failure` | `{reason, task_id, replace, rebuy}`, 201 with the replacement |
| GET, POST | `/v1/sales/orders/{id}/purchases` | links; link `{kind: purchase\|need, ref_id, line_id, item_id, note}` |
| POST, DELETE | `/v1/sales/orders/{id}/purchases/{link}/refresh`, `/v1/sales/orders/{id}/purchases/{link}` | |
| GET | `/v1/sales/orders/{id}/stock` | reservations of the order, `sales.order.read` |
| POST | `/v1/sales/orders/{id}/stock/sync` | reconcile now, `sales.order.update` |
| GET | `/v1/sales/dashboard?site` | manager dashboard, `sales.dashboard.read` |
| GET | `/v1/sales/orders/{id}/trace`, `/v1/sales/orders/{id}/margin` | `sales.dashboard.read` |
| GET | `/v1/sales/production/progress?order&project` | completion, scope filtered |
| GET | `/v1/sales/items?order&project&line&parent&roots&status&kind` | items with their tasks |
| GET | `/v1/sales/items/by-code/{code}` | scan: a group comes with its children |
| GET, PATCH | `/v1/sales/items/{id}` | notes, status of an item without tasks |
| POST | `/v1/sales/items/{id}/tasks`, `/ungroup` | extra task; leave or disband a group |
| GET | `/v1/sales/items/{id}/history`, `/label.svg?template` | |
| GET | `/v1/sales/tasks?order&item&assignee&status&order_level` | |
| POST, PATCH | `/v1/sales/tasks/{id}/status`, `/v1/sales/tasks/{id}` | `{status, cascade}`; assignee, text, assets |

## Kafka

| Kind | Name | Notes |
|---|---|---|
| out | `sales.category.v1`, `sales.product.v1`, `sales.asset.v1` | `sales.<type>.created`, `updated`, `deleted`, `restored` (the document), `purged` (ID) |
| out | `sales.promotion.v1` | `created`, `updated`, `deleted`, `restored` (the document) |
| out | `sales.order.v1` | `created`, `updated`, `amended`, `confirmed`, `cancelled`, `status_changed`, `received`, `document_added`, `invoice_requested`, `invoice_failed`, `project_created`, `purchase_linked`, `purchase_refreshed`, `purchase_unlinked`; data: IDs, number, status, site, project (no customer data) |
| out | `sales.item.v1`, `sales.task.v1` | items `created` (count), `synced`, `updated`, `grouped`, `ungrouped`, `failed`; tasks `created`, `updated`, `status_changed`; data: IDs, status, count |
| out | `sales.design.v1` | `attached`, `rescoped`, `removed`; data: IDs, count of selected items |
| out | `sales.label.v1` | `sales.label.print_requested`: template, item, site, short code, QR URL, copies, printer (consumed by devices) |
| in | `finance.quote.v1`, `finance.invoice.v1` | group `sales-finance`: mirrors documents carrying an `order_id` |
| out | `audit.records.v1` | `sales.<type>.create`, `update`, `delete`, `restore`, `purge`, `sales.product.export`; orders `create`, `update`, `amend`, `confirm`, `cancel`, `status`, `receive`, `generate_quote`, `generate_invoice`, `release_invoice`, `add_invoice`, `create_project`, `sync_items`, `link_purchase`, `refresh_purchase`, `unlink_purchase`; items `sales.item.update`, `group`, `ungroup`, `print_label`, `report_failure`; `sales.design.attach`, `rescope`, `remove`; `sales.task.create`, `update`, `update_status`; `sales.promotion.apply`; IDs only |

## Data (MongoDB `sales`)

| Collection | Content |
|---|---|
| `categories` | categories (unique partial index on `name_key`; `deleted_at`, `purge_at`) |
| `products` | products (unique partial multikey index on `sku_keys`; `deleted_at` with `category_id`, `kind`, `active`; `search_terms`; `components.product_id`; `purge_at`) |
| `assets` | product assets (`owner_type`, `owner_id`, `deleted_at`, `_id`; `file_id`) |
| `promotions` | promotions (unique partial index on `code_key`; `deleted_at`, `active`, `search_terms`) |
| `orders` | orders (`site_id`, `status`, `customer_id`, `number` unique, `documents.id`, `search_terms`, `deleted_at`) |
| `order_revisions` | amendment snapshots (`order_id`, `revision`) |
| `production_items` | items and groups (unique partial index on `code`; `order_id`, `line_id`, `project_id`, `parent_id`, `status`, `site_id`) |
| `production_tasks` | tasks (`order_id`, `item_id` + `position`, `assignee_id` + `status`, `status`) |
| `production_events` | append-only history (`item_id`, `order_id`) |
| `production_designs` | designs attached to items (`order_id`, `order_id` + `asset_id`; soft delete) |
| `purchase_links` | purchases linked to orders (`order_id`, `kind` + `ref_id`; soft delete) |
| `counters` | order number counters per site and year |
| `outbox`, `leases` | pending Kafka messages, lease jobs |

## Jobs

- `sales-purge` (every `SALES_PURGE_INTERVAL`): hard-deletes the products (with their assets) and categories
  deleted more than `SALES_PURGE_DELAY` ago, one transaction per document.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8095` | Listen address |
| `METRICS_ADDR` | `:9195` | Prometheus listener |
| `MONGO_URI`, `MONGO_DATABASE` | `mongodb://localhost:27017/?directConnection=true`, `sales` | MongoDB |
| `KAFKA_BROKERS` | `localhost:19092` | Outbox relay |
| `PRINCIPAL_PUBLIC_KEY` | required | Verifies `X-Atl-Principal` |
| `AUTHZ_URL` | `http://localhost:8081` | authz decisions and scope lookups |
| `FINANCE_URL` | `http://localhost:8091` | finance (customers, quotes, invoices) |
| `PROJECTS_URL` | `http://localhost:8088` | projects (creation of the project of an order) |
| `INVENTORY_URL` | `http://localhost:8085` | inventory (stock reservations of resold lines) |
| `SALES_PUBLIC_URL` | `https://atelier-maker.fr` | intranet address encoded in the QR codes of the labels |
| `SALES_TIMEZONE` | `Europe/Paris` | time zone of the order number year |
| `SALES_PURGE_DELAY` | `720h` | soft delete → purge delay |
| `SALES_PURGE_INTERVAL` | `1h` | purge job period |

Plus the common `APP_ENV`, `LOG_LEVEL`, `OTEL_EXPORTER_OTLP_ENDPOINT` (see
[environment variables](../quick-start.md#environment-variables)).
