# Sales

Status: step 1 (service skeleton, catalogue, attribute schemas, assets) implemented; steps 2 to 5 to do. The last part of this file ("Development context")
holds everything a new conversation needs to start building without the original discussion.

A generic catalogue and sales-order layer (new service `services/sales`) that becomes the entry point
for selling anything the makerspace produces (embroidered clothing, 3D-printed parts, ...). It does
not replace quotes, invoices or projects: it **generates** them and keeps them linked.

```
catalogue → sales order → quote → invoice(s)        (finance)
                       ↘ project → production items (projects)
                       ↘ purchase requests          (finance purchasing)
```

The order is the hub. Quote and invoice lines are derived from the order lines and stay editable
until issuance; after issuance the existing rules apply (no edit, credit notes only).

## Ownership

| Service    | Owns                                                                              |
|------------|-----------------------------------------------------------------------------------|
| `sales`    | catalogue, attribute schemas, promotions, orders, production items, tasks, assets |
| `finance`  | quotes, invoices, credit notes, payments, purchases (unchanged, fed by orders)    |
| `projects` | project container, roles, costs, needs (a project shows its order's items)        |
| `files`    | binary storage (3D files, embroidery designs, images); sales stores references    |
| `inventory`| stock; resold supplier items and consumed materials reference inventory items     |

Services talk through RPC and CloudEvents (outbox) like the existing ones. Every list is cursor
paginated, every write audited without PII, permissions declared in the catalogue and checked through
`authz`, IDs are ULIDs.

## Catalogue

- **Product**: name, SKU, description, kind (`good`, `service`, `design`), unit, price, VAT rate,
  cost price (optional), active flag, category, optional supplier + supplier reference (resold items),
  optional inventory item link.
- **Attribute schema** per product category: typed custom metadata (text, number, enum, bool, date),
  required or not. Examples: clothing has `size` and `colour`, a print has `material` and `infill`.
  Values are stored on the order line and on the production item; nothing is hard-coded to clothing.
- **Variants**: a product may declare variant axes (e.g. size, colour); each variant has its own SKU,
  price delta and stock link.
- **Assets**: files attached to a product or to a line/item (3D model, embroidery file, image, vector).
  An asset has a role (`design`, `quote_text`, `reference`, `other`) and a **scope**: `order`
  (shared by every unit), `line`, or `unit` (individual). Scope is set at order creation and can be
  changed later.
- **Bundles**: a product composed of other products (e.g. embroidered polo = blank polo + back design
  + name quote), expanded into order lines at order creation.
- CSV import/export, bulk edit, soft delete (see features).

## Customer-supplied versus resold goods

An order line has a `sourcing`:

- `resold`: we supply the item (catalogue product, optionally with a supplier reference). Needs a
  purchase when stock is insufficient; the purchase is linked to the line.
- `customer_supplied`: the customer brings the item. Not invoiced as goods (price 0), tracked in a
  receiving step (expected quantity, received quantity, condition notes, photos).
- `service_only`: only the work is sold.

## Order

- States: `draft → confirmed → in_production → ready → delivered → closed`, plus `cancelled`.
- Lines: product (or free line), quantity, unit price, VAT rate, sourcing, attribute values, assets.
- **Promotions**: percentage or fixed amount; scope line, product, category, or whole order; optional
  validity window, code, minimum amount, stacking rule (exclusive or cumulative). Applied discounts are
  stored as explicit order lines/adjustments so the invoice shows them. Creating or editing a promotion
  needs a dedicated permission; every application is audited.
- Customer from the finance customers; client contact by e-mail only (no client login).
- Actions: generate quote, generate invoice (full, deposit, or per delivery), create project,
  create purchase requests for missing resold items.
- A confirmed order is amended through revisions; invoices already issued are corrected by credit notes.

## Production

Creating (or syncing) the project from an order creates **production items**:

- One item per unit sold (a line of 20 hoodies gives 20 items), carrying the attribute values.
- **Parent/child**: tasks can be attached to a parent item so a single barcode covers many pieces.
  Typical use: a "box" or "batch" parent for 20 hoodies where only the parent is labelled; scanning the
  parent lists the children and lets the staff member act on all of them or one. Children may still get
  their own code on demand.
- **Tasks** per item, generated from a task template on the product (e.g. embroider back design,
  embroider name quote, finish, pack). A task has a status (`todo`, `in_progress`, `done`, `failed`,
  `skipped`), assignee, linked assets, free text (e.g. the quote's text) and timestamps.
  A task template can be marked `per_order` (done once for the whole order, e.g. digitise the common
  back design) or `per_unit`.
- **Failure and rework**: marking a task failed records the reason and opens a replacement unit
  (`replaces` link) which triggers a purchase need when the blank must be re-bought. The failed item
  keeps its full history; replacement stays in the same order line.
- **Suggestions**: "remaining" view per item and per order, with quick actions (start next task,
  mark done, report failure, order replacement).
- **Barcodes**: every item and parent has a short code, scannable (USB reader, camera) and printable
  through the existing label maker (QR plus text, same templates as inventory).
- **History**: append-only event log per item (who, what, when).

## Designs in bulk (designer)

- Attach an asset to many items at once with a chosen scope (all items of the order, a line, a
  selection, or individual files matched to items by a mapping such as CSV or by file name).
- Several different global designs per order are allowed (each asset targets a set of items).
- Scope changes are audited; individual assets can be promoted to global and the reverse.

## Purchasing trace

A purchase (supplier cloth, replacement blank) can be linked to an order line or item. The trace
supplier invoice → stock item → production item → sold line → customer invoice is queryable, and
margins per order (revenue, purchases, consumed materials, failed pieces) are computed from it.

## Dashboards (manager)

Order list and filters, completion percentage per order, tasks by status, late or blocked items,
failures and rework rate, workload per assignee, activity feed ("who did what"), margin per order.
Corrections available: add or replace an item, mark a piece missing or failed, reassign tasks.

## Client documents

The invoice and quote PDFs (Factur-X) are generated by finance from the order and include: line
descriptions with relevant attributes, discounts, VAT breakdown, payment terms and means, order
reference and delivery information. The customer receives them by e-mail from the sales
representative; no client portal.

## Integration with existing modules

- **Finance**: quote and invoice creation accept an order reference and prefilled lines; invoices keep
  the link back to the order. Existing manual quotes and invoices keep working unchanged.
- **Projects**: new projects use production items instead of the `products` sub-resource; existing
  projects and their products are left untouched (no data migration). The project page lists items,
  tasks and designs. Needs and costs stay.
- **Frontend**: new "Ventes" section (catalogue, orders, production board, dashboards); invoice and
  project pages link to their order. French UI with English translation.
- **Docs**: OpenAPI per service, dev docs, French user guide.

## Permissions (to declare in the catalogue)

`sales.product.*`, `sales.promotion.*`, `sales.order.*` (read, create, confirm, cancel),
`sales.item.*` (read, update task, report failure), `sales.asset.*`, `sales.dashboard.read`.
Project roles never receive treasury or global permissions.

## Delivery order

1. Service skeleton, catalogue, attribute schemas, assets (with `files`). **Done**: categories with typed
   attribute schemas, products (variants, bundles, task templates), assets, bulk actions, CSV import / export,
   30-day trash with purge, "Ventes" frontend section; `files` accepts 3D models (stl, obj, 3mf, step).
2. Orders, promotions, quote and invoice generation (finance integration). **Done**: promotions (percent or
   fixed, scopes, window, minimum, stacking, code), per-site orders with catalogue lines, bundles, sourcing
   and receipt of customer-supplied goods, status workflow, amendments with revisions, quotes and full /
   deposit / delivery invoices created in finance (`order_id` link, mirrored back through finance events),
   "Ventes" screens for orders and promotions.
3. Project creation, production items, tasks, parent/child, barcodes and labels. **Done**: the project of a
   confirmed order is created in the caller's name (`order_id` kept on the project) with one production item per
   unit sold, tasks from the product templates (`per_unit` and `per_order`), groups (one code for a batch,
   cascading task status), item status derived from the tasks, append-only history, sync after an amendment,
   labels through the shared `pkg/label` (QR, same formats as inventory) printed by devices, `sales.item.*`
   project permissions, "Ventes" production page and project links.
4. Failure/rework, purchasing trace, bulk design operations. **Done**: a failed unit keeps its history and opens a
   replacement (`replaces_id`, same line, group and designs, fresh tasks, optional project need for the blank, the
   line quantity unchanged); designs attach an asset to the order, a line, a selection or by a code mapping, can be
   promoted to global or restricted, and are inherited by new units; finance purchases (or project needs) are
   linked to an order, line or item, with the trace (line → items → purchases, documents) and the margin and
   rework rate behind `sales.dashboard.read`; web screens for all of it. Materials consumed from stock are not
   valued (stock reservation is deferred).
5. Dashboards, frontend and documentation finishing. **Done**: `GET /v1/sales/dashboard` (orders by status, progress, late orders, blocked items, failures and rework rate, workload per assignee, activity feed, margin per order) behind `sales.dashboard.read`, and the "Tableau de bord" screen; corrections use the item and task screens.

Each step ships with tests (target 85-90% coverage, testcontainers integration), OpenAPI, docs and
frontend, and must pass CI.

## Later versions

- **Stock reservation** (**Done**, after the five steps): confirming an order reserves the stock of resold inventory items so the same
  units cannot be promised twice. Reservations are released on cancellation, consumed on delivery, and
  shown as available versus reserved quantities in inventory; insufficient stock after reservation
  creates a purchase need. The first release only creates purchase requests for missing resold items and
  does not reserve anything; keep the order line to inventory item link so reservations can be added
  without reshaping orders.

## Scope limits

- No migration of existing projects (and their `products`): only new projects use the sales flow.

# Development context

## Requester and goal

The requester is the treasurer of the association (a makerspace). Income comes mostly from selling
embroidered / flocked clothing and from 3D-printed custom parts. The module must stay **generic** (not
clothing-specific): products carry customisable metadata and files (3D models, embroidery designs—global
design, individual quotes, global quotes—images, ...). It **replaces the old way of selling** but must
integrate into the working invoice and project flows, and those flows are adapted so everything works
seamlessly with it. Feel free to add standard modern ERP features beyond the lists below.

## Personas and needs

- **Treasurer (sales rep)**: sells embroidered clothing. Collects from the client the number of articles
  and the pieces to embroider, either supplied by the client or referenced from a supplier catalogue and
  resold to the client. Creates new sellable articles (a large design, a quote, a clothing piece, ...).
  Sets promotions on the whole invoice, on single articles and more. Generates a project straight from the
  invoice/order; all modules are linked to each other.
- **Staff member (realises the order)**: opens the project and lists every piece to make, with per-piece
  detail (text of the quote, associated files). Uses or generates barcodes per piece. Sets advancement
  status per task (e.g. quote done, large back design not yet). Gets quick actions/suggestions about what
  remains. Reports a failure; someone corrects it (e.g. order a new piece, start fresh) while the article
  keeps its history. Buys materials through a purchase and the whole chain (buy cloth, embroider, sell) is
  traced.
- **Manager**: oversees order completion through dashboards and graphs, sees several orders, follows who
  did what, corrects issues (missing or failed piece, ...).
- **Designer**: adds designs to an order with bulk operations. A back design may be global to the order
  while quotes are individual; the global/individual choice may come from the treasurer when creating the
  invoice but stays modifiable; two different designs may coexist in one order.
- **Client**: no intranet access; talks to the treasurer by e-mail; needs an easily readable invoice with
  all the information required.

## Decisions already taken (do not re-ask)

1. New service `services/sales` (not inside finance).
2. The **order is the hub**: it generates quote, invoice(s) and project.
3. Production: **one item per unit sold**, but tasks can be attached to a larger parent item so a single
   barcode covers many pieces (no 20 stickers on one order of hoodies).
4. Deliver the whole product as one release, built in the most logical order (see Delivery order).
5. Follow the project's development standards: tests above 85%, every step ships green, no useless
   comments, docs/OpenAPI/frontend integrated (see below).

## Development standards (from `AGENTS.md` and specs)

- Go 1.27 backend, TypeScript only for the frontend; Google style; short godoc/TSDoc; code and docs in
  English, UI and seeded data in French (English translation available).
- Files under 300 lines (600 max); no bloat; no useless comments.
- Configuration through env vars only; no data on local volumes (MongoDB and S3 only).
- Every list endpoint cursor paginated; every write audited without PII; IDs are Keycloak ID for users and
  ULID elsewhere; soft delete by default; bulk operations and CSV import/export where relevant.
- Permissions declared in the catalogue, checked through `authz`, deny by default.
- Tests: 85-90% coverage, integration tests with testcontainers; CI runs `pnpm exec biome ci .`,
  `pnpm typecheck` and the tests, so run the same checks before declaring a change done.
- Git: conventional commits, always signed (`git commit -S`), never any `Co-Authored-By` or AI
  attribution, branch prefix = commit type (`feat/`, `fix/`, ...), never commit on `main`; commits only
  when the user asks. CI/CD files: very short names, no comments, standard tools over custom actions, new
  branch.
- Every feature is finished across the whole stack: backend, OpenAPI, developer docs, French user guide,
  specs, web, i18n and the other services that consume it.

## Architecture rules to follow (`docs/specs/architecture.md`, `methodology.md`)

- One MongoDB database per service; stateless services; REST/JSON through the gateway under `/v1/`
  with an OpenAPI 3.1 file per service (`services/<name>/openapi.yaml`); ConnectRPC for synchronous
  internal calls; Kafka (`<service>.<aggregate>.v1`, CloudEvents) for async.
- Writes: one MongoDB transaction that appends the events, updates the current-state document and writes
  an audit record to the outbox; a relay publishes to Kafka. Plain CRUD with audit is acceptable for
  configuration-like data (catalogue, attribute schemas, promotions).
- Shared libs in `pkg/`: `audit`, `authzclient`, `outbox`, `eventstore`, `pagination`, `problem`,
  `principal`, `ids`, `s3x`, `csvx`, `mongox`, `config`, `httpx`, `arn`, `cloudevent`, `telemetry`.
- Health endpoints `/healthz` and `/readyz`; OpenTelemetry in every service.
- New service: add it to `go.work`, `docker-compose.yml`, `deploy/`, the gateway routes, the architecture
  table and the search indexing if its resources are searchable.

## What exists today (verified in the repository)

**Finance** (`services/finance/internal/`): packages `invoice`, `quote`, `party` (customers/suppliers),
`purchase`, `payment`, `expense`, `budget`, `money`, `doc` (document model), `pdf`, `facturx`, `store`, `api`.

- `money.Line`: `Description`, `Quantity` (int64), `Unit`, `UnitPriceCents`, `VATRateBP`, `DiscountBP`,
  `NetCents`, `VATCents`; `money.Compute(lines)` gives `Totals` (net, VAT, gross, per-rate breakdown);
  `money.Validate`. Amounts are integer cents, rates in basis points. A line has only a percentage
  discount today: whole-order and fixed-amount promotions need a new representation (explicit adjustment
  lines are the proposed approach).
- `invoice.Invoice` has `SiteID`, `ProjectID`, `QuoteID`, `CustomerID`, `Kind` (invoice or credit note),
  `Status` (draft then issued/paid/...), gap-free `Number`, `Lines`, `Totals`, seller/buyer snapshots,
  mentions, PDF reference; issued invoices are immutable (credit notes only). The ARN comes from
  `access.ARN(access.TypeInvoice, siteID, id)` with parents `access.Parents(siteID, projectID)`.
  Creation goes through `Service.Prepare(ctx, invoice.Input{...})` and `invoice.CreatedEffects`.
- `quote.Service.Convert` is the pattern for generating one document from another: validate state, call
  `Invoices.Prepare`, set the back-reference, then `store.Tx` with `store.Put` plus effects (audit/events)
  in one transaction. The order-to-quote and order-to-invoice generation should follow it and add an
  order reference field on both documents.
- Quotes and invoices already render PDFs (`doc.Document`, `pdf`, `facturx`) with seller/customer details.
  Client readability work belongs in `doc`/`pdf` (show attributes, discounts, order reference).
- API handlers live in `services/finance/internal/api` (`invoices.go`, `quotes.go`, `purchases.go`, ...),
  indexes in `store/store.go`, search terms through `Store.Terms`.

**Projects** (`services/projects/internal/`): packages `project`, `work`, `consumer`, `api`, `store`.

- Project lifecycle: `draft, quoted, in_progress, delivered, invoiced, closed`; optional customer link;
  project roles and API keys; projects only see their own treasury documents.
- `work` package has plain CRUD sub-resources written with audit in one transaction: `Need` (kinds
  `material, tool, consumable, product`; statuses `planned, requested, ordered, available`;
  `PurchaseRequestID`), `Product` (name, `Quantity`, `DoneQuantity`, notes) and manual `Cost`.
  `Product` is superseded by production items for new projects only (existing data stays as is); `Need`
  and `Cost` stay.
- `consumer` handles Kafka events from other services (the place to react to order events).

**Other services**: `inventory` (items, consumables, locations, labels, QR templates mini/small/medium/
large, purchases), `files` (presigned URLs, upload pipeline), `devices` (label printing mock, embroidery
library is a later theoretical design), `audit`, `authz`, `notifications`, `search`, `gateway`.

## Full-stack checklist for the new service and the touched ones

1. Backend `services/sales/internal/...` (api, store with indexes, domain packages, config, testenv) plus
   `cmd/sales`, `go.mod` and entry in `go.work`.
2. `services/sales/openapi.yaml`; update `services/finance/openapi.yaml` and
   `services/projects/openapi.yaml` for the new fields and endpoints. Generated API docs are rebuilt by
   `pnpm gen-api`; only edit the OpenAPI sources.
3. Permission catalogue entries (authz) and seeded roles (Trésorier, Coordinateur, Lab Manager, Membre,
   ...) updated with the new `sales.*` permissions.
4. Developer docs `docs/site/docs/dev/services/` (a `sales.md` page plus updates to `finance.md` and
   `projects.md`: endpoints, authorization, events, collections tables).
5. French user guide `docs/site/docs/guide/` (new sales guide; update the finance and project guides;
   audit actions page if audit actions are added).
6. Specs: `docs/specs/features.md`, `docs/specs/architecture.md` (service table), `docs/specs/project.md`
   (delivery order), this file.
7. Web (`web/src/`): API clients in `web/src/api/`, a `features/sales` area, French and English locale
   JSON files kept in parity (`t()` keys are typed, so a missing key fails typecheck), links from invoice
   and project pages to the order.
8. Infra: `docker-compose.yml`, `deploy/`, gateway routing, search indexing.
9. Verification: `go test` per touched service (coverage above 85%), `pnpm exec biome ci .`,
   `pnpm typecheck`, `pnpm exec vitest run`, Playwright where the repo already uses it.
   Re-verify file and package paths before editing; the checklist comes from the finance feature notes.

## Suggested first steps for the next conversation

1. Read `AGENTS.md`, `docs/specs/project.md` and this file; skim `services/finance/internal/invoice`,
   `quote/convert.go`, `money`, and `services/projects/internal/work`.
2. Create a `feat/sales-...` branch (never work on `main`).
3. Break the delivery order into a todo list and build step 1 (service skeleton, catalogue, attribute
   schemas, assets) with tests, OpenAPI, docs and frontend before moving on.
4. Stock reservation was deferred out of the first release and has since been built (see Later versions).
