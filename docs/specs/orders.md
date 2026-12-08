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

- **To do**: one line per garment left to make, on orders in production, filtered by order, technique or name.
  Its sheet gathers size, personal texts, machine files, mockups, notes and history.
- **Reservation**: a member reserves **one garment at a time**, across all orders; it shows on their home page.
  They validate each marking (time spent, comment) or report a failure; the reservation ends when nothing is
  left, or when they release it (a manager may too). Orders leaving production release it.
- **Orders**: progress and remaining time per order, then per operation; who is working on what.
- **Order detail**: items with search and filters, handover, article and operation setup, files.
- **Statistics** (managers): done and remaining work, time spent, forecast from the measured averages, failures,
  daily activity and log; across orders, the average time per technique and zone, to budget the next ones.

## Progress log

Each reservation, release, completion, failure and reopening is logged with its author and time. The time of a
marking is what the member declares, else the time since the reservation or the previous marking; under a minute or
over ten hours it is ignored. Reopening cancels the matching completion. The log holds no recipient name.

## Client intake

- **Spreadsheet**: download a blank XLSX generated from the order's articles (drop-down lists for article and size,
  one column per personal text), then import it with a preview and per-row errors.
- **Link**: a public form for one order, no account, filled by the client's **single referent** with the whole
  list. Random token (only its hash is stored), expiry date, can be closed or renewed. The referent reads and edits
  the list they submitted. Rate limited, never served from the public cache.

Items stay editable until production starts on them.

## Decisions (2026-12-07)

- Every member can see the garments left and reserve one, on any order in progress.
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
