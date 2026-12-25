---
title: finance
description: Customers, quotes, invoices (Factur-X), payments, purchases, expense claims, budgets, journal and FEC.
---

# finance

Quotes, invoices and credit notes under French rules, payments, purchases, expense claims, budgets and the
double-entry journal. The association is subject to VAT. Bank accounts belong to [bank-sync](./bank-sync.md); no
payment is ever initiated, and a payment cannot be changed. Invoices are exchanged through an approved e-invoicing
platform.

OpenAPI: [finance](/dev/api/finance).

## Permissions

Checked on the document with its site and project; a document that cannot be read answers 404. Only
closing a fiscal year and changing the quote template need a step-up.

| Action | Permission |
|---|---|
| Customers, suppliers | `finance.customer.*`, `finance.supplier.*`: `read`, `create`, `update`, `delete` |
| Customer record linked to oneself (`/v1/finance/me/customers`) | Signed-in user, never an API key. The notes are only announced (`has_notes`) |
| Quotes | `finance.quote.read`, `create`, `update` (also the status), `delete` |
| Send a quote for signature, get its links, withdraw | `finance.quote.update`; the request needs a signed-in user |
| Convert a quote | `finance.quote.update` and `finance.invoice.create` |
| Invoices | `finance.invoice.read`, `create` (also credit notes), `update`, `delete` |
| Issue, retry the archive, send to the platform | `finance.invoice.issue` |
| Read received invoices; answer them | `finance.received_invoice.read`; `finance.received_invoice.process` |
| Attach a received invoice to a purchase | `finance.received_invoice.process` and `finance.purchase.approve` |
| Import an invoice, a payment | `finance.invoice.import`, `finance.payment.import` (elevated) |
| Read payments; record one | `finance.payment.read`; `finance.payment.record` |
| Bank transactions and categories | `finance.payment.confirm` |
| Request a purchase | `finance.purchase.request` |
| Read purchases | Requester, or `finance.purchase.read` |
| Edit, order, receive, cancel a purchase | Requester, or `finance.purchase.approve` |
| Approve, refuse a purchase | `finance.purchase.approve`; never one's own request, API keys included |
| Attach the supplier invoice | `finance.purchase.approve` |
| Create, edit, submit an expense claim | `finance.expense.submit`, own claims only |
| Read, approve, refuse claims | `finance.expense.approve`; never one's own claim |
| Budgets | `finance.budget.manage`; a project budget is read with `finance.purchase.read` on the project |
| Journal, FEC | `finance.export.run` |
| Close a fiscal year | `finance.journal.close` (sensitive) |
| Quote template | `finance.template.manage` (sensitive to publish or restore) |
| Read settings; change them | `finance.invoice.read` on a site; `settings.organization.update` |

- Moving a draft to another project needs the same permission there.
- Naming a customer in a quote or an invoice needs `finance.customer.read`: the PDF shows their identity.
- Recording a payment with a `bank_transaction_id` also needs `finance.payment.confirm`.
- Approving, refusing and issuing send the `version` that was read; 409 `concurrent_modification` when it changed.
- A purchase or a claim is charged to a budget that the caller may read, of the same site and fiscal year, and of the
  same project or of none.
- Reading the settings, the journal, payments, bank transactions and the cash flow is audited.
- Once a document is final, only services delete its files or add archives: the
  [files](./files.md) service asks finance.
- Documents carry `capabilities`: what the caller may do now, given the state and the rights.

## Money

- Amounts are integer cents, quantities thousandths (`2500` = 2.5), rates basis points (`2000` = 20 %).
- VAT rates: 20, 10, 5.5, 2.1 and 0 %. A 0 % line needs `vat_exemption_reason` before issuing.
- VAT is computed once per rate, on the sum of its lines. The VAT shown on a line is only indicative.
- A line of kind `adjustment` deducts a discount or a deposit: negative quantity, positive price.

## Documents

| Object | States and rules |
|---|---|
| Customer, supplier | `company`, `individual` or `public_body`. The identity of an individual is sealed and found through a blind index |
| Quote | `draft`, `sent`, `signed`, `rejected`, `expired`. Number `D-<SITE>-<YEAR>-<NNNN>`. Converted once |
| Invoice, credit note | `draft`, `issued`, `partially_paid`, `paid`. After issuing, only payment and archive fields change |
| Received invoice | `received`, `approved`, `disputed`, `refused`, or `rejected` by the platform. Read only, with the original file |
| Payment | Settles invoices, credit notes, purchases and claims; `fees_cents` holds the fees of grouped payouts |
| Purchase | `requested`, `approved`, `ordered`, `partially_received`, `received`, `invoiced`, `paid`, or `rejected`, `cancelled` |
| Expense claim | `draft`, `submitted`, `approved`, `rejected`, `reimbursed` |
| Budget | Per site or project and fiscal year; the use is computed when read |

`order_id` links a quote or an invoice to its [sales](./sales.md) order.

## Lines

The lines of quotes and invoices form a tree: options and components name their `parent_id`. Purchases keep flat lines.

- A parent comes before its children, 4 levels deep and 500 lines at most. Adjustment lines have no parent or children.
- The quantity of a child is its total quantity, not per unit of the parent.
- `personalization` holds texts and files, 200 different files per document at most. The name, type and hash of a file
  come from [files](./files.md). A file new to the document must be readable by the caller (422 `not_readable`).
- Conversions and credit notes copy the tree and the layout. A partial credit note drops the `parent_id` of a line whose
  parent is left out.

`print` chooses how the PDF shows the lines. Amounts, totals and Factur-X data never depend on it:

| Field | Default | Effect |
|---|---|---|
| `options` | `tree` | `tree`: options under their line. `summary`: root lines, then one line per identical option (same product, description, unit, price, VAT and discount) with the summed quantities and amounts. Lines without a price are named under their parent |
| `personalization` | `true` | Texts and file names under the lines |
| `images` | `true` | Section "Visuels": each different picture once, with the numbers of its lines |

It is frozen with the lines. `GET …/{id}/pdf?options=&personalization=&images=` tries another layout on a draft; other
documents answer 409 `print_frozen`.

**Pictures** are small JPEG copies (480 pixels at most on the longest side): 24 pictures and 4 MiB per PDF. The others,
SVG files, pictures above 20 million pixels and unreadable ones are only named. The files of the lines are never attached to the PDF.

## Preview

`POST /v1/finance/quotes/preview` and `/invoices/preview` take the body of a creation and return a watermarked PDF.
Nothing is stored and no number is taken. `id` names the draft being edited, so that its files are not checked again.

## Signature

Only quotes are signed: an invoice needs no signature, and signing the PDF would break its Factur-X conformity.
`POST /v1/finance/quotes/{id}/signature` sends the PDF of a sent quote to [signatures](./signatures.md);
`signatures.envelope.v1` brings the result, and `…/signature/refresh` reads it at once. The quote becomes `signed`, or
`rejected` when the customer refuses. No other way signs a quote.

- `signature` on the quote holds the signed PDF and its certificate, two files of the quote.
- No e-mail is sent: staff hand over the customer link.
- Changing the status of a quote by hand withdraws its request. 503 `signature_unavailable`: Documenso is down.
- `accepted` quotes of older versions become `signed` at startup.

## Issuing an invoice

One transaction checks the draft, takes the next number, freezes the identities of the seller and buyer, stores the
legal mentions, posts the journal entry and writes the event.

- Numbers are `F-<SITE>-<YEAR>-<NNNN>` (`A-…` for a credit note). A failed transaction takes no number: there is
  never a gap.
- 409 `seller_incomplete`: the organization or finance settings miss a legal field.
- `GET /v1/finance/invoices/{id}/checks` lists what a draft lacks. `error` prevents the issuing; `warning` (IBAN,
  address of the customer…) does not. What the platform would reject, such as a missing SIREN, is an error only when a
  platform is configured.
- 409 `credit_exceeds_invoice`: the credit notes would exceed the invoice.
- An imported invoice keeps its number and date, and does not use the counters.

## Quote templates

Quotes are printed by [Typst](https://typst.app/docs/) 0.15 with a versioned template: a zip archive in MongoDB
(`quote_templates`, `quote_template_archives`). The first start publishes `internal/template/builtin` as version 1. When
a release changes it, the start publishes a new version, only if the current one is the last published by the service:
a template published or restored by staff is never replaced, and gets new fields by hand.

| Quote | Version used |
|---|---|
| Draft, preview | The current one: the last published or restored |
| Sent | The one it was sent with, until it goes back to draft |
| Sent before templates existed | Version 1 |

`GET /v1/finance/quote-templates/{id}/archive` gives everything needed to work on a template:

| File | Role |
|---|---|
| `main.typ` | The template, the only required file |
| Images, fonts | Used by `main.typ`. System fonts are not available |
| `atelier.typ` | Helpers: `quote`, `signature-field()`, `date-field()`, `city-field()`. Ignored on upload |
| `data.json` | A sample quote. Ignored on upload |
| `quote-pictures/` | Pictures of the sample quote. Reserved folder: filled for each quote, ignored on upload |
| `entry.typ` | Entry point: adds the "BROUILLON" watermark, then prints `main.typ`. Ignored on upload |

```bash
typst watch --font-path . entry.typ quote.pdf
```

Data of `quote`; every text is ready to print, and empty when it does not apply:

| Field | Content |
|---|---|
| `draft`, `number`, `issue_date`, `valid_until`, `subject`, `notes` | |
| `status` | `label`, `positive`; `none` on drafts and on the copy to sign |
| `seller`, `buyer` | `name`, `address` (list), `siren`, `siret`, `vat_number`, `email` |
| `lines` | `title` (first line of the description), `details`, `unit`, `quantity`, `unit_price`, `discount`, `vat_rate`, `total`, and the fields below |
| `lines[].number` | Printed number: `1`, `1.2` |
| `lines[].level` | Depth in the tree; 0 for a root line and in the summary |
| `lines[].section` | `options` for the summed-up options, which come last; empty otherwise |
| `lines[].full_details` | Rest of the description, components and personalisation. `details` is the same text cut at 40 lines or 3000 characters, for rows that cannot break across pages |
| `pictures` | `file` (path in `quote-pictures/`, empty when the picture is only named), `name`, `lines` ("lignes 1, 2") |
| `totals` | `net`, `gross`, `vat` (list of `rate`, `base`, `vat`; empty without VAT) |
| `payment` | `delay`, `late_penalty` |
| `vat_exemption` | "TVA non applicable, art. 293 B du CGI" when the settings have no VAT number and the quote no VAT |
| `bank` | `holder`, `rib`, `iban`, `bic`; `none` without IBAN |

- An upload is printed with four sample quotes first. 422 `template_invalid` gives the Typst error.
- A template uses each of the three signature fields once: the intranet reads their position for Documenso.
- A template that prints `lines` one after the other and ignores the other line fields and `pictures` stays correct:
  the totals add up and `details` holds the personalisation.
- Stored templates depend on the data and helpers: add fields, never rename or remove one.
- Typst runs in a temporary folder without environment, network, or files outside it, for 15 s and 256 MiB at most.
- Roles created before these permissions existed do not have them: add `finance.template.manage` and
  `finance.journal.close` by hand.
- `finance` does not start without the `typst` executable (`TYPST_BIN`, default `typst`). The image has it.

## PDF and Factur-X

The PDF is a PDF/A-3B file with the EN 16931 XML inside. After issuing, it is archived in [files](./files.md); the
job `finance-archive` retries a failure. The archived file is the reference.

Validate the output with `make validate-facturx`. It needs Docker and runs veraPDF and Mustang on sample invoices:

| Variable | Use |
|---|---|
| `MUSTANG_JAR` | Local jar instead of the download |
| `FACTURX_OUT` | Folder that keeps the PDF and XML files |
| `FACTURX_STRICT=1` | Fail on unexpected warnings |
| `VERAPDF_IMAGE`, `JAVA_IMAGE` | Other images |

## E-invoicing

`finance` speaks the AFNOR XP Z12-013 API (Flow and Directory services, version 1.3.0) with an approved platform
(plateforme agréée). [Super PDP](https://www.superpdp.tech/documentation/) is the default; another platform only
changes the URLs. The job `finance-einvoicing` sends what waits and polls what arrived. Without credentials nothing is
exchanged and issued invoices stay `not_configured`.

The customer decides the regime of an invoice, frozen when it is issued:

| `regime` | Customer | Exchange |
|---|---|---|
| `b2b` | French business (SIREN) | Factur-X sent to the customer through the platform, then its statuses |
| `b2c` | Individual | Factur-X sent for e-reporting only |
| `b2bint` | Foreign business | Factur-X sent for e-reporting only |
| `b2g` | Public body | `manual`: deposited by hand on Chorus Pro |

- `transmission.state`: `pending`, `sent`, `accepted`, `rejected`, `manual` or `not_configured`. `reasons` says why the
  platform rejected it; `POST …/{id}/transmit` sends it again.
- `transmission.events` holds the statuses of XP Z12-012, exchanged as CDAR messages. "Encaissée" (212) is sent for the
  payments that make the VAT due: services, unless VAT is paid on debits.
- Received invoices are read from Factur-X, CII or UBL. A file that cannot be read is kept, flagged `unreadable`.
- `POST /v1/finance/received-invoices/{id}/answer` approves, disputes or refuses (`reason` from the AFNOR lists), and the
  supplier is told. `…/purchase` makes the invoice the supplier invoice of a received purchase of the same supplier.
- `GET /v1/finance/e-invoicing` gives the state of the connection.

Not covered: Chorus Pro, sales without an invoice, purchases from foreign suppliers, corrections of e-reporting data.
Mixed goods and services sold to a consumer may be rejected by the platform. The VAT regime, which sets the reporting
periods, is configured on the platform.

`TestLifecycleValidation` (build tag `validation`, package `internal/einvoice`) checks the CDAR messages with the
[FNFE schematron](https://fnfe-mpe.org/): set `CDAR_XSLT` to its XSLT file and `MUSTANG_JAR` to a Mustang jar.

## Bank matching

Each imported transaction gets suggestions, which write nothing until a treasurer confirms them.

| Signal on an open invoice | Score |
|---|---|
| Its number is quoted | 50 |
| Same amount as the amount due | 50 |
| Customer already paid by this counterparty | 30 |
| Buyer name in the text | 30 |
| Amount is an instalment (1/2 to 1/12) | 25 |
| Booked before the issue date | −20 |

A suggestion needs 40. Outgoing transactions are matched to purchases and claims of the same amount. Until then, the
invoice shows `provisional_paid_cents`. The payment has the amount, direction and date of the transaction (409
`transaction_mismatch`), in euros only (409 `currency_not_supported`). Confirming writes the payment, the settlement and the entry together; a
difference is recorded as fees.

**Categories**: about 80 are seeded, and treasurers can add some. A transaction is categorised from earlier choices
for the counterparty, then the matched document, then keywords, until someone reviews it (`?review=pending`).
`POST /v1/finance/bank-transactions/reclassify` recomputes the unreviewed ones.

## Accounting

Entries are balanced, numbered without gap per site and fiscal year, and never changed. Accounts and journals are
set in the finance settings; the defaults are:

| Flow | Journal | Debit | Credit |
|---|---|---|---|
| Invoice (reversed for a credit note) | `VE` | 411000 | 706000, 445710 |
| Supplier invoice | `AC` | 606000, 445660 | 401000 |
| Approved claim | `OD` | Account of the category, 445660 | 467000 |
| Payment received | `BQ` | 512000, 627000 (fees) | 411000 |
| Payment made | `BQ` | 401000, 467000 or 411000 | 512000 |

A fiscal year that has ended can be closed, site by site and for good: `POST /v1/finance/journal/closing`. Every write
dated in it then answers 409 `fiscal_year_closed`: record it with a date of an open year. The first month of the fiscal
year cannot change any more.

A credit note refunds at most what the customer paid in excess (409 `refund_exceeds_payment`).

Individuals appear under a code, never a name. The FEC export has the 18 legal columns, tab separated, in
ISO-8859-15. `ValidDate` is the day the entry was posted.

## Events and audit

| Topic | Content |
|---|---|
| out `finance.*.v1` | Invoices, quotes, payments, purchases, expenses, budgets, customers, suppliers |
| out `audit.records.v1` | Every write, the FEC export and the audited reads |
| in `bank.transaction.v1` | `imported` |
| in `signatures.envelope.v1` | Result of the signatures |

`finance.purchase.received` carries one receipt (`receipt_seq`) with its lines (`item_id`, `quantity`,
`unit_cost_cents`), only those linked to an inventory item.

## Data

Database `finance`: `customers`, `suppliers`, `quotes`, `invoices`, `payments`, `purchases`, `expenses`, `budgets`,
`bank_transactions`, `categories`, `journal_entries`, `counters`, `settings`, `data_keys`, `outbox`, `locks`, `received_invoices`, `platform_messages`,
`platform_state`.

The counterparty and remittance of bank transactions and the notes on individuals are sealed. The start seals what older
versions stored in clear.

**Erasure**: a deleted individual without issued invoice nor signed quote (purchase for a supplier) is erased within the
hour. Otherwise the job waits `FINANCE_RETENTION_YEARS` after the end of the fiscal year of the last document. Erasing
destroys the key of the person: their invoices stay, with their archived PDF only.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Uploads to files, reads the settings |
| `FILES_URL` | `http://localhost:8084` | Archive, files and pictures of the lines |
| `SIGNATURES_URL` | `http://localhost:8097` | Electronic signature |
| `FINANCE_SIGNED_REDIRECT_URL` | empty | Page shown after signing |
| `FINANCE_SEARCH_KEY` | derived from `CRYPTO_KEK` | Blind index key, base64 of 32 bytes; required with Barbican |
| `FINANCE_BANK_TOPIC` | `bank.transaction.v1` | Bank transactions |
| `FINANCE_JOB_INTERVAL` | `5m` | Archive retries, quote expiry, exchanges with the platform |
| `FINANCE_RETENTION_YEARS` | `10` | Years before a deleted individual with accounting documents is erased |
| `EINVOICING_CLIENT_ID`, `EINVOICING_CLIENT_SECRET` | empty | OAuth client of the platform; both or none |
| `EINVOICING_FLOW_URL` | `https://api.superpdp.tech/afnor-flow` | Flow service |
| `EINVOICING_DIRECTORY_URL` | `https://api.superpdp.tech/afnor-directory` | Directory service |
| `EINVOICING_TOKEN_URL` | `https://api.superpdp.tech/oauth2/token` | OAuth tokens |
| `FINANCE_TIMEZONE` | `Europe/Paris` | Issue date and year of the numbers |

It also needs the KEK variables.
