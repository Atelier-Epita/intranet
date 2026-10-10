# Phase 4–7 service contracts

Extends [phase 1](./phase1-contracts.md) and [phase 2–3](./phase2-contracts.md) contracts.

## Ports (local)

| Service       | HTTP | Metrics |
|---------------|------|---------|
| projects      | 8088 | 9188    |
| notifications | 8089 | 9189    |
| finance       | 8091 | 9191    |
| bank-sync     | 8092 | 9192    |
| search        | 8093 | 9193    |
| devices       | 8094 | 9194    |

Internal endpoints (`/internal/v1/...`) are never routed by the gateway.

## Projects service

Most interactions are oriented around projects (features.md "Project management").

- Project aggregate (event sourced): name, description, site_id, owner_id (creator), status
  `draft → quoted → in_progress → delivered → invoiced → closed` (transitions validated, `cancelled` from any non-final
  state), customer_id optional (finance, ID only), tags, created_at.
- Membership and rights live in authz as project roles. On creation the projects service (service principal
  signed with `PRINCIPAL_SIGNING_KEY`) creates two project roles through the authz REST API:
  `Responsable` (every `catalog.Project` permission) and `Participant` (read, needs, products, files read/write,
  events create, issue report, purchase request), and assigns the owner to `Responsable`.
  The project document keeps a denormalised `member_ids` list (kept in sync on every assignment the projects
  service makes, and from `authz.assignment.v1` events for project roles) to list "my projects".
- Needs: `{id, kind: material|tool|consumable|product, description, quantity, unit, item_id?, status:
  planned|requested|ordered|available, purchase_request_id?}`.
- Products to make: `{id, name, quantity, done_quantity, notes}`.
- Manual cost entries: `{id, label, amount_cents, currency EUR, date}`; costs endpoint aggregates manual
  entries + inventory consumption (`GET /v1/inventory/projects/:id/costs`, forwarded principal) + finance
  purchases later (extension point).
- Files through the files service with owner `atl:projects:<site>:project/<id>` (derived permissions
  `projects.file.read/write`).
- Links: events (`GET /v1/events/occurrences?project=`), inventory items (`project_id`), borrowing sheets.
- Lists filtered with authz Lookup scope (`projects.project.read`) + `mine` (member_ids); admin mode with
  `projects.project.read_all` lists everything.
- ARNs: `atl:projects:<site>:project/<id>` (+ sub-resources `need/<id>`, `product/<id>`, `cost/<id>`).
- Events: `projects.project.v1` (created, updated, status_changed, member_added, member_removed, deleted).
- Erasure: consume `members.member.erased` → remove from member_ids (authz already removes assignments).

## Finance service

Replaces Abby (features.md "Money"). The association is **subject to VAT**; customers may or may not be.
Amounts are integer cents (EUR); VAT rates in basis points (2000, 1000, 550, 210, 0).

- **Customers / suppliers**: kind `company|individual|public_body`, legal name, SIREN/SIRET, VAT number,
  billing address, emails, optional `user_id` link (customer), payment terms. Customer and supplier PII
  (individuals) encrypted with `cryptox.Keyring` in events; searchable by a normalised name token index.
- **Quotes (devis)**: lines `{description, quantity (milli-units), unit, unit_price_cents (HT), vat_rate_bp,
  discount_bp}`, totals computed server side, validity date, status `draft|sent|accepted|rejected|expired`,
  optional project_id, PDF rendering, conversion to an invoice.
- **Invoices**: `draft → issued → partially_paid → paid`, credit notes (`credit_note`) for any correction
  after issuance (issued invoices are immutable). Number assigned atomically at issuance from a gap-free
  sequence per site and year (`F-<SITE>-<YYYY>-<NNNN>`, credit notes `A-…`), stored in a dedicated counter
  collection updated in the issuing transaction. Mandatory French mentions (seller identity from authz
  organisation settings, SIRET, VAT number, dates, due date, late penalties, 40 € recovery fee for
  professionals, VAT breakdown). Issuance requires `finance.invoice.issue` (sensitive). PDF generated at
  issuance and stored in the files service; **Factur-X** (PDF/A-3 with embedded CII XML, EN 16931/BASIC
  profile; PDF/A-3B and EN 16931 validated offline with veraPDF and Mustang), archived 10 years (no
  deletion). E-invoicing platform (PA) adapter: interface + no-op.
- **Payments**: manual entry or matched from bank transactions (`bank.transaction.v1` from bank-sync):
  automatic suggestion by amount + invoice number in the remittance text, confirmation by a treasurer;
  SumUp payouts recorded as grouped payments. Permissions: `finance.payment.read` (project scoped: a payment
  settling only documents of one project carries that `project_id`), `finance.payment.record` and
  `finance.payment.confirm` (bank transaction matching), both global and sensitive.
- **Purchases**: request (`finance.purchase.request`, project or site budget, lines with optional inventory
  item_id) → approval (`finance.purchase.approve`, sensitive) → ordered → received, possibly in several partial receipts
  (`partially_received`, optional body `{lines: [{line_id, quantity_milli}]}`); each receipt publishes
  `finance.purchase.received` `{purchase_id, site_id, project_id?, receipt_seq, lines: [{item_id, quantity, unit_cost_cents}]}`
  with only the newly received quantities, consumed by inventory to add consumable stock and update unit cost; lines
  also carry `line_id` and `quantity_milli`; the idempotency key is purchase ID + line ID + receipt sequence
  (`purchase:<id>:<line>:<seq>`, legacy events without `receipt_seq`: `purchase:<id>:<line>`); `quantity` is in item units) → supplier invoice attached (file) → paid.
- **Expense claims (notes de frais)**: requester (`finance.expense.submit`) → treasurer approval
  (`finance.expense.approve`) → reimbursed (payment). Receipt photo optional (files service).
- **Budgets**: per site and per project (`finance.budget.manage`); consumption computed from approved
  purchases, expenses and invoices.
- **Lists and dashboard**: list `status` filters take comma lists; invoices filter `overdue` (unpaid, due before
  today Europe/Paris), `due_before`, `due_after`; `q` searches quotes and invoices (number, subject, customer name via
  blind index) and purchases (title, supplier reference, supplier name). Document responses carry per-caller
  `capabilities`. `GET /v1/finance/summary?site=` returns the dashboard figures (unpaid, approvals, top budgets) filtered
  by scope. Finance settings are read with `finance.invoice.read` at site level (or `settings.organization.update`).
- **Bank accounts view**: read through bank-sync (`finance.account.read`); finance stores only account IDs.
- **Accounting**: double-entry journal entries generated for issued invoices/credit notes, payments,
  purchases, expenses (simplified French associative chart of accounts, configurable mapping);
  FEC export (18 columns, tab separated, per fiscal year and site, `finance.export.run`, audited).
- **Project treasury**: project members see only their project's quotes, invoices and purchase requests
  (project-scoped permissions); spending approval requires global permissions.
- ARNs: `atl:finance:<site>:<type>/<id>` with types customer, supplier, quote, invoice, payment, purchase,
  expense, budget, journal. Customers and suppliers may use site `*`.
- Events: `finance.invoice.v1`, `finance.quote.v1`, `finance.payment.v1`, `finance.purchase.v1`
  (incl. `finance.purchase.received`), `finance.expense.v1`, `finance.budget.v1`.

## Bank-sync service

Read-only bank synchronisation (features.md "Money"; banks: LCL and Wise).

- **Providers** behind one interface: `wise` (Wise Platform API, read-only personal/business token, balances
  and statements), `enablebanking` (PSD2 AIS aggregator covering LCL: application JWT signed with a private key,
  user consent redirect flow, consent expiry), `mock` (development, deterministic fake transactions).
- **Connections** per site (`finance.account.manage`, sensitive): provider, credentials/tokens encrypted with
  `cryptox.Keyring` (subject = connection ID), consent `expires_at`; event `bank.connection.consent_expiring` 7 days
  before expiry (notifications later) and `bank.connection.consent_expired`.
- **Accounts**: IBAN masked except last 4, currency, balance snapshot; **transactions**: provider ID (dedup key),
  booking/value dates, amount cents (signed), currency, counterparty name, remittance information, raw
  category. Sync job (lease) every `BANK_SYNC_INTERVAL` (default 6h) + manual trigger; incremental by date.
- Reads (`finance.account.read`, sensitive) audited; lists filtered by site scope.
- ARNs (finance permission namespace): `atl:finance:<site>:account/<id>`, `atl:finance:<site>:connection/<id>`
  (authz checks `finance.account.read` / `finance.account.manage` against them).
- Events: `bank.transaction.v1` (`imported` with `{transaction_id, account_id, site_id, amount_cents,
  currency, booking_date, counterparty, remittance}`), `bank.connection.v1`.

## Notifications service

In-app notification centre, e-mail, Discord webhooks and signed generic webhooks (features.md "Notifications").
No browser push. All identifiers in English (see [english-identifiers](./english-identifiers.md)).

- **Sources** (catalogue of notification types, each with default channels and a recipient rule), consumed from
  Kafka: borrowing reminders (`borrowing.reminder.due_soon|overdue` → borrower), borrowing approval requested
  (→ holders of `borrowing.sheet.approve` on the site), inventory low stock and issue reported/maintenance due
  (→ holders of `inventory.issue.handle` / `inventory.maintenance.manage` on the site), purchase and expense
  approval requested / decided (→ approvers / requester), invoice paid (→ invoice creator), bank consent expiring /
  expired (→ holders of `finance.account.manage`), training expiring (→ member), new public event (opt-in),
  project member added (→ member), monitoring alerts from Alertmanager (`POST /internal/v1/alerts` →
  alert mailing list `ALERT_EMAIL` + holders of `notifications.broadcast.send`).
  Recipients "holders of permission P on resource R" are resolved through authz (new RPC
  `LookupSubjects(permission, resource) → user IDs`, additive proto change).
- **Channels**: `in_app` (stored, unread/read, pagination), `email` (SMTP relay, Google Workspace in production,
  rate limited queue, FR/EN templates by member locale), `discord` (webhook URL), `webhook` (generic HTTPS POST,
  JSON CloudEvent body, `X-Atl-Signature: sha256=<HMAC>` with a per-webhook secret, retries with backoff,
  delivery log). Webhook URLs and secrets encrypted with the keyring.
- **Preferences**: per user × notification type × channel (defaults from the catalogue); users manage their own
  webhooks; organisation-wide webhooks need `notifications.webhook.manage`; broadcasts need
  `notifications.broadcast.send`.
- **Delivery**: idempotent per (source event ID, recipient, channel); failures retried by a lease job;
  undeliverable after N attempts → marked failed (visible to the user / admins).
- Erasure: consume `members.member.erased` → delete the member's notifications, preferences and webhooks.
- ARNs: `atl:notifications:*:webhook/<id>`, `atl:notifications:*:broadcast/<id>`.
- Events: `notifications.delivery.v1` (`failed`).

## Search service

Main search bar backend (features.md "Search"): fuzzy search across every resource the caller may read.
OpenSearch 3.x, port 8093 (metrics 9193). English identifiers only.

- **Indexing**: consumes the domain topics (`members.member.v1`, `inventory.item.v1`, `inventory.location.v1`,
  `events.event.v1`, `projects.project.v1`, `borrowing.sheet.v1`, `finance.customer.v1`, `finance.supplier.v1`,
  `finance.quote.v1`, `finance.invoice.v1`, `finance.purchase.v1`). On each event it fetches the current resource from
  the owning service REST API with a service principal (payloads may hold encrypted PII) and upserts or deletes the
  search document. Backfill / reindex job (lease) pages through the list endpoints; admin trigger
  `POST /v1/search/reindex` (`settings.organization.update`).
- **Search document**: `{type, id, title, subtitle, keywords, site_id, project_id?, url, acl}` where `url` is the
  English web route (`/app/inventory/<id>`, `/app/members/<id>`, `/app/events/<id>`, `/app/projects/<id>`,
  `/app/borrowing/<id>`, `/app/finance/invoices/<id>`, …) and `acl` holds what filtering needs
  (`visibility`, `invitee_ids`, `creator_id`, `member_ids`, `borrower_id`). No private PII is indexed: members only by
  display name, external borrowers never by name, finance individuals only by their pseudonymous label.
- **Query**: `GET /v1/search?q=&types=&limit=` (q ≥ 2 chars, limit ≤ 20) → `{items: [{type, id, title, subtitle, url}]}`
  (shape already used by the web SearchBar). Fuzzy multi-match (typo tolerant, prefix on the last token, French + ASCII
  folding analyzers), filtered per type with authz `LookupResources` scopes of the type's read permission
  (`all` / `sites` / `projects` / `ids`) plus ACL rules (private events: invited or creator; own sheets).
  Results grouped and ranked; per-request scope cache. Rate limiting stays in the gateway.
- **Erasure**: `members.member.erased` → delete the member document and remove the ID from ACL fields.
- Compose: `search` (apps profile, 127.0.0.1:8093) depends on `opensearch` (profiles search + apps).

## Devices service

Machine integrations (features.md "Integration with machines"). Port 8094 (metrics 9194). English identifiers.
External devices only use the HTTP API through the gateway; Kafka stays internal.

- **Registry**: device `{id, kind: label_printer|printer_3d|cutter|embroidery|raspberry_pi|other, name, site_id,
  location_id?, model, status: online|offline|error|disabled, last_seen_at, config}` (`devices.device.*`).
  Secrets inside `config` (Moonraker API key, …) encrypted with the keyring.
- **Device credentials**: each device gets an authz API key owned by the device (new API key owner kind `device`,
  created by the devices service with a service principal; grants limited to the device's own agent endpoints),
  shown once at registration, rotatable, revoked on device deletion. Agents call `/v1/devices/agent/*` with it.
- **Agent API**: `POST /v1/devices/agent/heartbeat` (status, metadata), `GET /v1/devices/agent/jobs?wait=` (pending
  jobs for this device, long-poll ≤ 30 s), `POST /v1/devices/agent/jobs/{id}/ack|done|fail`.
- **Label printing**: consumes `inventory.label.print_requested` → print job for an online label printer of the
  item's site (round robin; queued when none online). Job payload: label SVG URL + raw fields (the URL is the
  device-authenticated agent endpoint `GET /v1/devices/agent/jobs/{id}/label.svg`, not a presigned URL).
  The payload includes `template` and the agent SVG endpoint forwards it to inventory; legacy requests
  and jobs without it use `medium` (62×29 mm), so the printer uses the same format as the preview.
  `mock` driver in the reference agent; no real printer protocol yet.
- **3D printers (Moonraker)**: per device Moonraker URL + API key; a lease job polls `printer.objects.query`
  (state, progress, temperatures) and the job history (`server.history.list`), storing prints
  `{moonraker_job_id, filename, status, started_at, ended_at, filament_used_mm, user_id?, project_id?}`.
  Mainsail has no user notion: prints are attributed manually (user/project) in the intranet; optional filament
  spool mapping to an inventory consumable posts a stock `out` movement on attribution.
- **Cricut and embroidery**: design file libraries per project (files service, owner
  `atl:devices:<site>:device/<id>` or the project ARN) plus manual job logging with consumables used.
  Embroidery machine remote storage (the machine browsing the current project's designs) stays **theoretical**:
  documented design only, no implementation (features.md: "TODO later").
- **Raspberry Pis**: generic devices using heartbeat + jobs with free-form payloads.
- ARNs: `atl:devices:<site>:device/<id>`, `atl:devices:<site>:job/<id>`. Events: `devices.device.v1`,
  `devices.job.v1` (`queued`, `done`, `failed`), `devices.print.v1` (3D prints).
