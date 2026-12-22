---
title: finance
description: Customers, quotes, invoices (Factur-X), payments, purchases, expense claims, budgets, journal and FEC.
---

# finance

Quotes, invoices and credit notes under French rules, payments, purchases, expense claims, budgets and the
double-entry journal. The association is subject to VAT. Bank accounts belong to [bank-sync](./bank-sync.md); no
payment is ever initiated, and a payment cannot be changed. There is no connection to an e-invoicing platform yet.

OpenAPI: [finance](/dev/api/finance).

## Permissions

Checked on the document with its site and project; a document that cannot be read answers 404. None needs a step-up.

| Action | Permission |
|---|---|
| Customers, suppliers | `finance.customer.*`, `finance.supplier.*`: `read`, `create`, `update`, `delete` |
| Quotes | `finance.quote.read`, `create`, `update` (also the status), `delete` |
| Convert a quote | `finance.quote.update` and `finance.invoice.create` |
| Invoices | `finance.invoice.read`, `create` (also credit notes), `update`, `delete` |
| Issue, retry the archive | `finance.invoice.issue` |
| Import an invoice, a payment | `finance.invoice.import`, `finance.payment.import` (elevated) |
| Read payments; record one | `finance.payment.read`; `finance.payment.record` |
| Bank transactions and categories | `finance.payment.confirm` |
| Request a purchase | `finance.purchase.request` |
| Read purchases | Requester, or `finance.purchase.read` |
| Edit, order, receive, cancel a purchase | Requester, or `finance.purchase.approve` |
| Approve, refuse, attach the supplier invoice | `finance.purchase.approve` |
| Create, edit, submit an expense claim | `finance.expense.submit`, own claims only |
| Read, approve, refuse claims | `finance.expense.approve`; never one's own claim |
| Budgets | `finance.budget.manage`; a project budget is read with `finance.purchase.read` on the project |
| Journal, FEC | `finance.export.run` |
| Read settings; change them | `finance.invoice.read` on a site; `settings.organization.update` |

- Moving a draft to another project needs the same permission there.
- Reading the journal, payments and bank transactions is audited.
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
| Quote | `draft`, `sent`, `accepted`, `rejected`, `expired`. Number `D-<SITE>-<YEAR>-<NNNN>`. Converted once |
| Invoice, credit note | `draft`, `issued`, `partially_paid`, `paid`. After issuing, only payment and archive fields change |
| Payment | Settles invoices, credit notes, purchases and claims; `fees_cents` holds the fees of grouped payouts |
| Purchase | `requested`, `approved`, `ordered`, `partially_received`, `received`, `invoiced`, `paid`, or `rejected`, `cancelled` |
| Expense claim | `draft`, `submitted`, `approved`, `rejected`, `reimbursed` |
| Budget | Per site or project and fiscal year; the use is computed when read |

`order_id` links a quote or an invoice to its [sales](./sales.md) order.

## Issuing an invoice

One transaction checks the draft, takes the next number, freezes the identities of the seller and buyer, stores the
legal mentions, posts the journal entry and writes the event.

- Numbers are `F-<SITE>-<YEAR>-<NNNN>` (`A-…` for a credit note). A failed transaction takes no number: there is
  never a gap.
- 409 `seller_incomplete`: the organization or finance settings miss a legal field.
- 409 `credit_exceeds_invoice`: the credit notes would exceed the invoice.
- An imported invoice keeps its number and date, and does not use the counters.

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

Known warning: `BR-FR-05_BT-22_PMT` for a consumer, who does not owe the recovery fee.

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
invoice shows `provisional_paid_cents`. Confirming writes the payment, the settlement and the entry together; a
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

Individuals appear under a code, never a name. The FEC export has the 18 legal columns, tab separated, in
ISO-8859-15.

## Events and audit

| Topic | Content |
|---|---|
| out `finance.*.v1` | Invoices, quotes, payments, purchases, expenses, budgets, customers, suppliers |
| out `audit.records.v1` | Every write, the FEC export and the audited reads |
| in `bank.transaction.v1` | `imported` |

`finance.purchase.received` carries one receipt (`receipt_seq`) with its lines (`item_id`, `quantity`,
`unit_cost_cents`), only those linked to an inventory item.

## Data

Database `finance`: `customers`, `suppliers`, `quotes`, `invoices`, `payments`, `purchases`, `expenses`, `budgets`,
`bank_transactions`, `categories`, `journal_entries`, `counters`, `settings`, `data_keys`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Uploads to files, reads the settings |
| `FILES_URL` | `http://localhost:8084` | Archive |
| `FINANCE_SEARCH_KEY` | derived from `CRYPTO_KEK` | Blind index key, base64 of 32 bytes; required with Barbican |
| `FINANCE_BANK_TOPIC` | `bank.transaction.v1` | Bank transactions |
| `FINANCE_JOB_INTERVAL` | `5m` | Archive retries, quote expiry |
| `FINANCE_TIMEZONE` | `Europe/Paris` | Issue date and year of the numbers |

It also needs the KEK variables.
