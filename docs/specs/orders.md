# Textile orders (production tracking)

Status: **draft**, to be validated. Replaces the spreadsheets used to follow embroidery / flex orders.

## Principles

- An order **is a project** ([features](./features.md#project-management)): customer, lifecycle, files, quotes and
  invoices are reused. This module adds production tracking inside the `projects` service.
- Everything internal lives in the member area (`/app`), designed for phones first.
- Statuses, progress and remaining time are computed from tasks, never typed by hand.

## Model

| Entity    | Content                                                                                       |
|-----------|-----------------------------------------------------------------------------------------------|
| Article   | Garment of an order: label, colour, sizes, mockups, production sheet, operations              |
| Operation | Label, zone (back, heart, sleeve), technique (embroidery, flex), minutes, DST / SVG file, notes, optional personal text |
| Item      | One garment: recipient, size, article, personal texts, handed over at                         |
| Task      | Item × operation: `todo → claimed → done`, or `failed` (with reason, can be redone)           |

Item status is derived: `not_started`, `started`, `partial`, `finished`, `failed`, `given`.
Files (DST, mockups, production sheet) are project files; the `files` service already accepts DST, EXP, PES and JEF.

## Member area

- **To do**: open tasks grouped by order and operation, so a batch of the same design is run on one machine setup.
  A member takes some, sees the file and instructions, marks them done or failed, or releases them.
- **Orders**: progress and remaining time per order, then per operation; who is working on what.
- **Order detail**: items with search and filters, handover, article and operation setup, files.

## Client intake

- **Spreadsheet**: download a blank XLSX generated from the order's articles (drop-down lists for article and size,
  one column per personal text), then import it with a preview and per-row errors.
- **Link**: a public form for one order, no account, filled by the client's **single referent** with the whole
  list. Random token (only its hash is stored), expiry date, can be closed or renewed. The referent reads and edits
  the list they submitted. Rate limited, never served from the public cache.

Items stay editable until production starts on them.

## Decisions (2026-12-07)

- Every member can see the open tasks and take some, on any order in progress.
- Payment is followed per order (quotes and invoices), not per recipient.

## Security and data

- Permissions in the catalogue: `projects.order.read`, `projects.order.manage`, `projects.order.produce`.
- Whoever may produce an order can read its project files (machine files, production sheet, mockups) and add
  some, without changing or deleting the others.
- A personalised task may carry its own machine file (one phrase, one DST). It is dropped when the text changes,
  and kept when the client sends the same text again. Open tasks without one show as "to prepare".
- Existing deployments add `projects.order.read` and `projects.order.produce` to the `Membre` role by hand
  (roles are only seeded when missing).
- Collected data is limited to the recipient name and the garment choices.
- Every write is audited without PII; recipient data follows the project's deletion rules.

## Delivery

1. Backend: articles, items, tasks, permissions, API.
2. Member area: to do, orders, order detail.
3. XLSX template and import.
4. Public link.

Out of scope: online payment, stock reservation of garments, driving the embroidery machine.
