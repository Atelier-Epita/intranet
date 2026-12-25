# Features

Every list below is a minimum, not an exhaustive limit.
All seeded data (roles, statuses, categories, notification templates, ...) is in **French**.

## Main page (public)

When not logged in it must show the main page of the association:
presentation, poles, public upcoming events, contact, legal footer.

- Content is hard-coded (edited through code later), except data already stored in settings
  (association name, address, RNA, SIRET, contact, hosting provider, ...).
- Public and unauthenticated: exposed to scraping and DDoS. It must be server-side rendered, cached
  and very cheap to serve (HTTP caching, Valkey cache for public data, gateway rate limiting).

## Onboarding

New members fill a form at their first login, before anything else: first and last name, personal e-mail, phone
and Discord link (when enabled); profile photo and second factor are optional. An administrator can ask a member
to fill it again at their next visit.

They then sign the blocking documents of the association (member charter, rules) in Documenso. Staff publish each
document as PDF versions, choose whether it blocks the intranet or is only reminded, and decide for every new version
whether everyone signs again. Members find their signed copies in "My documents".

## Event management

The association hosts events and machine/room reservations in the makerspace.

- Every member can create an event. **No approval**, overlapping events are allowed
  (a meeting and a machine booking can happen at the same time).
- Event visibility:
  - New events in the web creation form default to `public`.
  - `public`: listed on the main page, no authentication.
  - `private`: details visible only to invited people. Being authenticated is not enough.
    Invitations target specific members, groups (roles, including project roles) or everyone holding
    `events.event.read_private` on the event scope; the creator and managers always see it.
  - Option "afficher comme réservé" (`show_as_busy`) on private events: people who cannot see the details
    still see the time slot and room/machines as reserved ("Réservé"), without title or description
    (also in the public planning and ICS feeds when enabled).
- Recurring events (RRULE) are supported.
- Flag "external guests may attend". No registrations, no attendance, no capacity.
- Events can be linked to a project and to inventory items (e.g. a machine booking).
- Main page planning: next 5 days (today included), with navigation further.
- Calendars:
  - Global public calendar pushed to Google Calendar through the API (near real time).
  - Global public ICS feed.
  - Per-user tokenised ICS feed (revocable) including private events the user may see.

## Members management

Frontend for Keycloak and Google Workspace accounts, managed by association administrators.

- Member creation provisions: Google Workspace account (every member gets one) → Keycloak user linked to the
  Google identity (Keycloak only logs in through Google). The Keycloak ID is the member primary key.
- No membership dues.
- Membership terms: renewed every year automatically; history of terms kept.
- Member statuses are customisable in the UI (seed: active, alumni, honorary, board, ...).
- Member history: membership terms, roles over time, poles, mandates (bureau positions), participation in projects and events.
- Trainings (formations):
  - Training types are configurable (name, related tools, validity duration, ...).
  - Validating a training is a permission that can be granted to any role.
  - Trainings are **indicative only**: no software lock on machines, the user is responsible for their own safety.
    The UI shows warnings when a user without the training borrows/books a tool.
- Individual API keys management (see [security](./security.md)).
- Departure: soft delete for 15 days then hard delete; Workspace account disabled (Workspace deletion stays manual).
  See [security](./security.md) for erasure rules.

## Authentication & permissions management

See [security](./security.md).

- Custom roles with a wide list of fine-grained permissions, restricted to resources (IAM-like, allow only, deny by default).
- Global roles vs project roles. Projects can never get global permissions (treasury, members, ...).
- A global role may be mapped to a Keycloak role.
- API keys for users and projects, multiple per owner, scoped, IP restricted, logged like a user.
- Login history stored.
- Seeded roles: Super-administrateur (every permission), Bureau, Trésorier, Coordinateur, Lab Manager, Membre, Invité.

## Project management

Most interactions are oriented around projects (e.g. an order → a project centralising everything).

- Everyone can create their own project.
- Lifecycle: `draft → quoted → in_progress → delivered → invoiced → closed`.
- Light by default: a project only shows the modules it needs (needs, products, costs, treasury, files, events, inventory,
  production). Presets choose the modules, their order, tags and first needs; people with `projects.preset.manage` edit
  them. Hiding a module keeps its data.
- Needs: materials, tools, consumables, list of products to make.
- Cost tracking (consumables used, purchases, linked invoices).
- File storage (S3).
- Project roles and project API keys.
- Optional customer link.
- Integrates with events, inventory, purchasing and finance.
- Project treasury: projects see only their own quotes/invoices/purchase requests; spending requires approval
  from someone with the corresponding global treasury permission.
- Production of a sale: the project is the source of truth of its completion ([sales](./sales.md)).
  - One item per unit sold and one per option of each unit, each with its own status: to do, waiting (delivery,
    customer, other), in progress, done, failed.
  - Tasks from the product templates, scannable codes, groups (one code for a batch), designs attached in bulk,
    append-only history.
  - Stickers through the label maker, with a format listing the options of a piece and their state.
  - Failures open a replacement, with a purchase need on request.
  - Completion dashboard: progress per line, late or blocked production, workload per assignee, recent activity.
  - When the order is amended, the project shows it and updates its production on request.
- No time tracking; the only deadline is the delivery date of an order.

## Integration with machines

External devices only talk to the HTTP API (with API keys). Kafka is internal only.

- Label maker: mock driver for now; labels contain a QR code + human readable text.
- 3D printing: Moonraker (Mainsail) sync: printer status, print history, filament consumption.
  Mainsail has no user notion: prints are attributed manually (user/project) in the intranet.
- Embroidery machine (Maison Broderie MIRROR): **TODO later, theoretical design only.**
  Target: the intranet acts as remote storage the machine connects to, exposing a concise library limited to
  the current project designs (multiple iterations per project), jobs launched manually on the machine.
- Cricut: no API; design file library (SVG) + job and consumable logging.
- Raspberry Pis: generic device registry with API keys, no specific goal yet.

## Inventory management

- Tools and consumables, with usage and training indications.
- Locations: customisable tree. Default node types: site → room → furniture → shelf → bin.
  Items may be attached to any node (not necessarily a bin).
  - Every location has a short code (`L-7K3QZ0MD`) that never changes, and a QR label in the same formats as the items.
  - Scanning it opens the location: the items stored there and in its sub-locations, with their status, so that the
    ones currently out show too.
- QR labels (label maker integration).
  - Mini (20×20 mm), small (40×20 mm), medium (62×29 mm) and large (90×50 mm) SVG sticker templates.
  - Every format keeps a QR and the complete short code. Names wrap; larger formats add the makerspace
    logo and item details. The chosen template applies to preview, download and queued printing.
- Consumables quantities with units (meters, grams, sheets, ...). Stock increases are computed from
  supplier invoices / purchase receipts.
- Low-stock alerts available, **disabled by default**.
- Maintenance: periodic (scheduled by any member) and issue-based. Any member can handle an issue.
- Borrow, maintenance and issue history.
- Bulk operations and CSV import/export.

## Borrowing sheet

Moving borrowing sheets from pen and paper to the app.

- Borrowers: members (no ID document needed, profile reused), EPITA students, staff, external people.
- Non-members: ID document photo; automatic extraction (first name, last name, birth date) for
  **French CNI (2021+ model)** and **EPITA student cards**. Other documents accepted as photos, manual entry.
  Extracted fields are always editable before submission.
- Process:
  1. Create sheet, select items (manual or QR scan; scanning an item label offers to borrow it), due date
     (one-tap choices).
  2. Photos at checkout (QR codes detected in photos to pre-fill items, always editable manually).
  3. Electronic signature (Documenso) of a generated PDF of the sheet, on the device or on the borrower's
     phone through a QR code; the signed PDF and its certificate are kept with the sheet.
  4. Approval by a member before checkout (a member borrowing may approve their own sheet).
  5. Automatic reminders before/after due date when the borrower has a usable contact.
  6. Return (partial returns allowed) with photos; returned items detected from QR codes.
- No deposit (caution).
- ID photo deleted 1 day after complete return. Name + birth date archived (see [security](./security.md)).

## Money (treasury)

Replaces the "Abby" app. Every listed feature is a minimum.

- Customers: companies, individuals, EPITA (a company). Stored for reuse, optionally linked to a user.
- Quotes (devis) and invoices (factures), credit notes (avoirs), integrated with projects.
- Lines of quotes and invoices form a tree with their personalisation, always stored in full. The user chooses how the
  PDF shows it: options as a tree or summed up, personalisation and pictures shown or not. A picture is printed once,
  files are never attached.
- Preview of a quote or an invoice while filling the form. Quotes are signed by the customer in Documenso (`signed`
  replaces "accepted"); invoices are never signed.
- The association is **subject to VAT** (not exempt): VAT rates per line, customers may or may not be VAT exempt.
- French legal invoicing rules: gap-free sequential numbering, mandatory mentions, no edit after issuance (credit notes only),
  10-year archiving, Factur-X PDF. Missing information is shown before issuing.
- E-invoicing and e-reporting through an approved platform (AFNOR XP Z12-013 API): invoices sent according to the customer
  (B2B, B2C, foreign, public), supplier invoices received, answered and attached to purchases.
- Suppliers, purchase requests, purchase orders, receipts (linked to inventory and projects), approval by authorised persons.
- Expense claims (notes de frais): requester → treasurer, receipt photo optional.
- Bank accounts per site (LCL, Wise), read-only sync, consent renewal without losing accounts, automatic payment matching (transfers, SumUp payouts, instalments and several payers per invoice).
- A long bank history can be backfilled from a date, and already imported transactions can be reclassified; invoices matched only provisionally show as paid in orange until confirmed.
- Bank transactions are classified with an extensible French-association category tree; the most probable category and match count as effective until a person with `finance.payment.confirm` reviews them ("to review" queue).
  No payment integration in the app.
- Budgets per site / project.
- Accounting export following standard formats (FEC).
- Which accounts a user sees and manages is determined by permissions.
- No HR features, no dues, no reporting module.

## Sales

Entry point for selling what the makerspace produces (details in [sales](./sales.md)).

- Catalogue of goods, services and designs with sale price, VAT rate, optional cost, unit and SKU.
- Tree of categories and products, rearranged by drag and drop. A category passes its attributes, options and
  personalisation to what is below it, and prefills new products.
- Categories define typed attribute schemas (text, number, choice list, yes/no, date); products set default
  values and pick up to three variant axes; variants have their own SKU, price delta and stock item.
- Options: a product accepts categories whose products can be sold with it (an embroidery on a sweatshirt), in several
  levels, each with its own price.
- Personalisation: texts, files or images to give for each line sold, required or not.
- Bundles group other products with quantities; production task templates (per order or per unit).
- Files attached to products (embroidery designs, 3D models, quote texts, references) through `files`.
- Soft delete with a 30-day trash, bulk actions, CSV import / export.
- Promotions (percentage or fixed amount; order, line, product or category scope; validity window, minimum
  order, code, exclusive or cumulative) kept as a snapshot on the orders that use them.
- Customer orders per site (`C-<SITE>-<YEAR>-NNNN`): catalogue lines with options, bundles expanded, free lines, resold /
  customer-supplied / service-only sourcing, receipt of customer goods, status workflow, amendments of
  confirmed orders with a reason and revisions.
- Quotes and invoices (full, deposit, delivery) generated as drafts in finance, linked both ways and kept in
  sync with payments.
- Production: a confirmed order creates its project, which follows the [production](#project-management). The order shows
  a read-only summary of it.
- Purchases are linked to orders, lines and items, with the trace and the margin of an order.
- Manager dashboard: active orders with completion, late orders, waiting items, failures, rework rate and margin per
  order.
- Stock reservation: confirming an order reserves the stock of resold inventory consumables (held in inventory, available
  versus reserved), the shortage becomes a project purchase need, cancelling releases and delivering consumes.

## Notifications

- Channels: in-app notification center, e-mail, Discord webhooks, generic webhooks (signed).
- Many notification sources; users configure their preferences and webhooks themselves.
- Examples: borrowing due/overdue, low stock, new event, maintenance due, issue reported, approval requested/granted,
  invoice paid, bank consent expiring, training expiring, alerts.
- No browser push. Nothing must break if the user refuses browser notifications.
- Monitoring alerts follow the notification scheme and are also sent to an alert mailing list (env var).

## Search

- Main search bar: fuzzy search across every resource the user may access, results menu under the bar.
- Narrowed search bars: filter/sort the list below, no menu.
- Search as you type (debounced, see [frontend](./frontend.md)). Backend: OpenSearch.

## Sharing

- Discreet share button in the top bar: creates a short link `https://<web>/s/<id>` to the current page and
  state (search, filters, order, open window), and copies it to the clipboard. Opening it follows the normal login
  flow and access checks.
- The window of a single record (member, item, invoice, customer, event…) has the same button in its header.
- Links expire after 180 days; sharing the same page again renews it ([decision](./decisions/2026-12-21-short-links.md)).

## Bulk operations

- Pagination everywhere (cursor-based). Main lists take `sort=<field>` or `sort=-<field>`, among documented fields.
- Bulk create/edit/delete for most data types.
- CSV import and export; each import format documented (info bubble in UI + docs).
- Soft delete by default, hard delete after a configurable delay (default 1 day, members 15 days);
  "Force delete" option for immediate hard delete (permission-gated).
