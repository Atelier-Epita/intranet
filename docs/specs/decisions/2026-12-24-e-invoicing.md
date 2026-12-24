# E-invoicing (2026-12-24)

| Question | Decision |
|---|---|
| Signature of invoices | None. Only quotes are signed; Documenso rewrites the PDF, which is then no longer Factur-X. Copies signed before stay downloadable as files of the invoice |
| Platform | Any approved platform with the AFNOR XP Z12-013 API (Flow and Directory services 1.3.0). Super PDP by default, chosen by URLs and an OAuth client |
| Regime | From the customer: `b2b` (e-invoicing), `b2c` and `b2bint` (e-reporting), `b2g` (Chorus Pro, by hand). Frozen when the invoice is issued |
| Format sent | The archived Factur-X file, EN 16931 profile, for every regime. The platform extracts the e-reporting data |
| Statuses | CDAR messages of XP Z12-012: we send approved, disputed, refused and collected, and read them all |
| Arrival | Polling by a job, not webhooks: nothing to expose, and the same code for every platform |
| Incomplete draft | Checked before issuing: legal gaps block, the rest warns. The user decides, since an issued invoice cannot be changed |
| Received invoices | Their own list, with global permissions: they are addressed to the organisation, not to a site. Attaching one to a purchase gives it a site |
| Accounting | Attaching posts the purchase entry from the totals of the purchase, as for an invoice typed by hand |
