# Phase 2–3 service contracts

Extends [phase 1 contracts](./phase1-contracts.md) (conventions, identity, authorization model still apply).
Reference implementations: `services/audit` (small), `services/members` (event sourcing, CSV, jobs),
`services/authz` (RPC). Shared helpers: `pkg/lease` (single-replica jobs), `pkg/csvx` (CSV import/export),
`pkg/s3x` (S3 + presigned URLs), `pkg/cryptox` (+ `barbican.Load`), `pkg/mongox/mongotest`, `pkg/kafkax/kafkatest`.

## Ports (local)

| Service   | HTTP | Metrics |
|-----------|------|---------|
| files     | 8084 | 9184    |
| inventory | 8085 | 9185    |
| events    | 8086 | 9186    |
| borrowing | 8087 | 9187    |
| vision    | 8090 | —       |

Gateway routes to add: `/v1/files`, `/v1/inventory`, `/v1/events`, `/v1/public/events`, `/v1/public/calendar`,
`/v1/borrowing`.

## Sites

Site IDs are slugs managed by authz (`paris`, `strasbourg`). Every site-scoped document stores `site_id`.
Parents passed to authz checks: `atl:settings:<site>:site/<site>` and, when linked to a project,
`atl:projects:<site>:project/<id>`.

## Files service

Generic attachment storage for every module except identity documents (borrowing stores those itself,
encrypted, in the `atelier-identity` bucket).

- A file is attached to an owner resource ARN (e.g. `atl:inventory:paris:item/01J…`).
  Permission rule: reading a file requires `<service>.<type>.read` on the owner ARN; uploading or deleting
  requires `<service>.<type>.update` (derived from the ARN service and leaf type; projects use
  `projects.file.read` / `projects.file.write`).
- Upload: `POST /v1/files` multipart (`file`, `owner` ARN, optional `parents` ARNs, optional `purpose`
  e.g. `photo`, `document`, `design`). Images (jpeg, png, webp, heic, gif) are converted to webp,
  EXIF stripped, max dimension configurable, plus a thumbnail. SVG sanitised. Other types stored as is
  within an allow-list (pdf, csv, txt, embroidery/cutting formats: dst, exp, pes, jef, svg).
- `GET /v1/files/:id` metadata; `GET /v1/files/:id/url?variant=original|thumb` → `{url, expires_at}`
  short-lived presigned GET; `GET /v1/files?owner=<ARN>` paginated; `DELETE /v1/files/:id` (soft delete,
  purge job removes S3 objects); bulk delete by owner on owner erasure (consume `*.erased`/`*.deleted`
  events later).
- Internal: services may call the same API with the forwarded principal.
- Events: `files.file.v1` (`uploaded`, `deleted`).

## Inventory service

- Items: `kind` = `tool` | `consumable` | `machine`; name, description, category, brand/model, serial,
  site_id, location_id, status (`disponible`, `emprunte`, `en_maintenance`, `hors_service`, `perdu`),
  required_training_type_ids (indicative), photos (file IDs), purchase info (price, date, supplier free text),
  project_id optional (project-owned items), tags, custom fields (map).
  Consumables: unit (`piece`, `m`, `g`, `kg`, `ml`, `l`, `feuille`), quantity, low_stock_threshold
  (alerts disabled by default: setting per site), unit_cost.
- Volume: 100k+ items, 150k+ consumables → every list filter backed by an index; narrowed search with a
  normalised token index; cursor pagination only.
- Locations: customisable tree per site (node types configurable; default `site`, `salle`, `meuble`,
  `etagere`, `bac`), materialised path for subtree queries; items attach to any node.
- Stock movements (consumables): `in` | `out` | `adjust`, quantity, reason, project_id, reference
  (e.g. purchase receipt id). Project cost = Σ out × unit_cost.
- Maintenance: plans (periodic: every N days/uses, assigned to anyone) generating tasks; issues
  (reported by any member with photos; status `ouvert`, `en_cours`, `resolu`); history per item.
- Labels: short code per item (`A-<base32>`), QR content `https://<public host>/q/<short code>`,
  label rendering endpoint (SVG) with QR + human readable text; `GET /v1/inventory/resolve/:code`
  → item (used by QR scans). Print jobs go to the devices service later (mock now: event
  `inventory.label.print_requested`).
- Custody: item status changes on borrowing events (`borrowing.sheet.checked_out`,
  `borrowing.sheet.items_returned`) consumed from Kafka; inventory is the owner of item status.
- Bulk: CSV import/export (items, consumables, locations), bulk edit/move/delete.
- ARNs: `atl:inventory:<site>:item/<id>`, `atl:inventory:<site>:location/<id>`,
  `atl:inventory:<site>:maintenance/<id>`, `atl:inventory:<site>:issue/<id>`.
- Events: `inventory.item.v1`, `inventory.stock.v1` (`moved`, `low`), `inventory.maintenance.v1`,
  `inventory.issue.v1`, `inventory.label.v1`.

## Events service

- Event: title, description, starts_at, ends_at, all_day, timezone (default Europe/Paris), site_id,
  location (free text) and optional item IDs (machine booking), project_id optional, visibility
  `public` | `private`, external_guests_allowed, recurrence (RFC 5545 RRULE + exceptions), created_by.
  No approval, overlaps allowed.
- Public API (anonymous, cached by the gateway): `GET /v1/public/events?from&to` (occurrences expanded,
  max 62 days window, only public events), `GET /v1/public/calendar.ics` (public events, next 12 months).
- Authenticated: CRUD `/v1/events`, occurrences `GET /v1/events/occurrences?from&to&site&project`
  (private events filtered by `events.event.read_private` scope), per-user ICS token management
  (`POST /v1/events/me/calendar-token` returns a revocable URL `/v1/public/calendar/<token>.ics` including the
  private events the user may read; token stored hashed).
- Google Calendar: push public events (create/update/delete, recurrence) to a configured calendar through
  the Calendar API (service account, env `GOOGLE_SA_JSON_FILE`, `GOOGLE_CALENDAR_ID`), behind an interface
  with a fake when not configured; retries through a Kafka-driven worker; mapping event ↔ Google ID stored.
- ARNs: `atl:events:<site>:event/<id>`.
- Events: `events.event.v1` (`created`, `updated`, `deleted`).

## Borrowing service (after inventory and files)

Defined when inventory and files are merged; it consumes the inventory REST API with the forwarded principal
and the vision service with a service principal.
