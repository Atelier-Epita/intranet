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
  `brouillon → devis → en_cours → livre → facture → clos` (transitions validated, `annule` from any non-final
  state), customer_id optional (finance, ID only), tags, created_at.
- Membership and rights live in authz as project roles. On creation the projects service (service principal
  signed with `PRINCIPAL_SIGNING_KEY`) creates two project roles through the authz REST API:
  `Responsable` (every `catalog.Project` permission) and `Participant` (read, needs, products, files read/write,
  events create, issue report, purchase request), and assigns the owner to `Responsable`.
  The project document keeps a denormalised `member_ids` list (kept in sync on every assignment the projects
  service makes, and from `authz.assignment.v1` events for project roles) to list "my projects".
- Needs: `{id, kind: materiau|outil|consommable|produit, description, quantity, unit, item_id?, status:
  a_prevoir|demande|commande|disponible, purchase_request_id?}`.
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

- **Customers / suppliers**: kind `entreprise|particulier|administration`, legal name, SIREN/SIRET, VAT number,
  billing address, emails, optional `user_id` link (customer), payment terms. Customer and supplier PII
  (individuals) encrypted with `cryptox.Keyring` in events; searchable by a normalised name token index.
- **Quotes (devis)**: lines `{description, quantity (milli-units), unit, unit_price_cents (HT), vat_rate_bp,
  discount_bp}`, totals computed server side, validity date, status `brouillon|envoye|accepte|refuse|expire`,
  optional project_id, PDF rendering, conversion to an invoice.
- **Invoices**: `brouillon → emise → partiellement_payee → payee`, credit notes (`avoir`) for any correction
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
  (`partiellement_recue`, optional body `{lines: [{line_id, quantity_milli}]}`); each receipt publishes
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
