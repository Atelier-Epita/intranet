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
- Delegated authorization: when the derived permission is denied (403, not on authz errors) and the owner
  service has a delegate in `FILES_DELEGATES` (`service=url,...`, e.g.
  `borrowing=http://borrowing:8087,inventory=http://inventory:8085`), files calls
  `POST <delegate>/internal/v1/attachments/authorize` with `{owner, parents, action: "read" | "write"}` and the
  caller `X-Atl-Principal` token (timeout `FILES_DELEGATE_TIMEOUT`, default 3 s, no caching). 204 → allowed;
  401/403/404 → 403 (original problem kept); other status or timeout → 503. Anonymous callers are never
  delegated. Delegates implement the business rules of their owner resources:
  - borrowing, `atl:borrowing:<site>:sheet/<id>`: read = sheet read rule (member borrower, creator,
    `borrowing.sheet.read`, `read_all`, `approve`); write = member borrower or creator while the sheet is
    `draft`, `awaiting_signature`, `pending_approval`, `checked_out` or `partially_returned`, otherwise `borrowing.sheet.update`.
  - inventory, `atl:inventory:<site>:issue/<id>` (issue photos, purpose `issue`): read = reporter or
    `inventory.item.read` on the issue item; write = reporter or `inventory.issue.handle`, or
    `inventory.issue.report` while the issue is `open`.
  `/internal/...` routes require a principal token and are never routed by the gateway (it only proxies
  `/v1/...` prefixes).
- Events: `files.file.v1` (`uploaded`, `deleted`).

## Inventory service

- Items: `kind` = `tool` | `consumable` | `machine`; name, description, category, brand/model, serial,
  site_id, location_id, status (`available`, `borrowed`, `in_maintenance`, `out_of_service`, `lost`),
  required_training_type_ids (indicative), photos (file IDs), purchase info (price, date, supplier free text),
  project_id optional (project-owned items), tags, custom fields (map).
  Consumables: unit (`piece`, `m`, `g`, `kg`, `ml`, `l`, `sheet`), quantity, low_stock_threshold
  (alerts disabled by default: setting per site), unit_cost.
- Volume: 100k+ items, 150k+ consumables → every list filter backed by an index; narrowed search with a
  normalised token index; cursor pagination only.
- Item pickers request `sort=recent_usage`: descending `last_used_at`, then descending ID. Usage is
  recorded with checkout, return and stock-out writes; duplicate custody events do not move the timestamp.
  Items without recorded usage follow by descending ID. Composite cursors include the timestamp and ID,
  remain permission/site filtered, and are not interchangeable with the default ascending-ID cursors.
- Locations: customisable tree per site (node types configurable; default `site`, `room`, `furniture`,
  `shelf`, `bin`), materialised path for subtree queries; items attach to any node.
- Stock movements (consumables): `in` | `out` | `adjust`, quantity, reason, project_id, reference
  (e.g. purchase receipt id). Project cost = Σ out × unit_cost.
- Maintenance: plans (periodic: every N days/uses, assigned to anyone) generating tasks; issues
  (reported by any member with photos; status `open`, `in_progress`, `resolved`); history per item. Issue photos
  are files owned by the issue ARN (report first, upload with purpose `issue`, then `PATCH` the issue `photos`);
  files delegates their authorization to inventory (see Files service).
- Labels: short code per item (`A-<base32>`), QR content `https://<public host>/q/<short code>`.
  `GET /v1/inventory/label-templates` is cursor paginated. Formats: mini 20×20 mm (QR + complete code),
  small 40×20 mm (+ name and logo), medium 62×29 mm (+ site and location, default), large 90×50 mm
  (+ category, brand/model and serial when available). SVG dimensions are physical millimetres; text is
  fitted to its column and the code is never shortened. Every QR includes a four-module quiet zone;
  modules smaller than 0.3 mm return `422 label_too_small`. Preview: `GET /items/:id/label.svg?template=`;
  print: `POST /items/:id/print-label` with `{template, copies}`. The template travels in
  `inventory.label.print_requested` through devices to the printer. `GET /v1/inventory/resolve/:code`
  returns the item scanned from a label.
- Custody: item status changes on borrowing events (`borrowing.sheet.checked_out`,
  `borrowing.sheet.items_returned`) consumed from Kafka; inventory is the owner of item status.
- Bulk: CSV import/export (items, consumables, locations), bulk edit/move/delete.
- ARNs: `atl:inventory:<site>:item/<id>`, `atl:inventory:<site>:location/<id>`,
  `atl:inventory:<site>:maintenance/<id>`, `atl:inventory:<site>:issue/<id>`.
- Events: `inventory.item.v1`, `inventory.stock.v1` (`moved`, `low`), `inventory.location.v1`
  (`created`, `updated`, `moved`, `deleted`; one `moved` per node of a moved subtree, `updated` with
  `changed: [ancestors]` per descendant of a renamed node), `inventory.maintenance.v1`,
  `inventory.issue.v1`, `inventory.label.v1`.

## Events service

- Event: title, description, starts_at, ends_at, all_day, timezone (default Europe/Paris), site_id,
  location (free text) and optional item IDs (machine booking), project_id optional, visibility
  `public` | `private`, external_guests_allowed, recurrence (RFC 5545 RRULE + exceptions), created_by,
  `invitees` (`user_ids` Keycloak UUIDs max 500, `role_ids` / `project_role_ids` ULIDs max 50 each),
  `invite_read_private_holders` (default false), `show_as_busy` (default false). No approval, overlaps allowed.
- Private visibility (single rule, `event.Access.Level`): full details for the creator, managers
  (`events.event.update` on the event scope, `events.event.manage_all` in admin mode), invited users, members of
  an invited global or project role (authz `SubjectRoles` RPC, fetched once per request) and, when
  `invite_read_private_holders`, holders of `events.event.read_private` on the event scope. Otherwise the event
  is hidden (404), or, with `show_as_busy`, shown redacted: `busy: true`, title "Réservé", no description,
  creator, project nor invitees; slot, site, location and items kept. Events stored before invitations have no
  flag and are read as `invite_read_private_holders: true` (read-time default, kept on the next update).
- Public API (anonymous, cached by the gateway): `GET /v1/public/events?from&to` (occurrences expanded,
  max 62 days window, public events plus busy private ones with `busy: true`), `GET /v1/public/calendar.ics`
  (same, next 12 months; busy entries as `SUMMARY:Réservé`, `CLASS:CONFIDENTIAL`, no `DESCRIPTION`).
- Authenticated: CRUD `/v1/events`, occurrences `GET /v1/events/occurrences?from&to&site&project`
  (visibility rule above, busy occurrences redacted), per-user ICS token management
  (`POST /v1/events/me/calendar-token` returns a revocable URL `/v1/public/calendar/<token>.ics` evaluated as
  the owner, roles included; token stored hashed).
- Google Calendar: push public events only (busy private events are never pushed) (create/update/delete, recurrence) to a configured calendar through
  the Calendar API (service account, env `GOOGLE_SA_JSON_FILE`, `GOOGLE_CALENDAR_ID`), behind an interface
  with a fake when not configured; retries through a Kafka-driven worker; mapping event ↔ Google ID stored.
- ARNs: `atl:events:<site>:event/<id>`.
- Optimistic concurrency: `PATCH /v1/events/:id` accepts an optional `version` (body, or `If-Match`) and
  `DELETE` an optional `If-Match` / `?version=`; a stale version → 409 `version_conflict`. Without it the last
  write wins (backward compatible); the web client always sends the version it loaded.
- Events: `events.event.v1` (`created`, `updated`, `deleted`).
- Consumes `members.member.v1` `members.member.erased` (group `events-erasure`, member ID = subject, or
  `data.id`): revokes the member's calendar token and removes them from `invitees.user_ids` (audited
  `events.event.update` with `fields: [invitees]`). `created_by` keeps the opaque Keycloak ID (no PII stored).
  Idempotent; unknown payload fields are ignored.

## Borrowing service

Borrowing sheets replace the paper process (features.md "Borrowing sheet").

- Borrowers: members (`borrower.kind = member`, Keycloak ID, no identity document) or external persons
  (`ExternalPerson` aggregate, own ULID, optional later link to a member). External person PII (names, birth
  date, contact) is encrypted with `cryptox.Keyring` (subject = person ID); the identity document photo is
  stored encrypted (sealed bytes) in the `atelier-identity` bucket, never through the files service.
- Identity extraction: `POST /v1/borrowing/identity/extract` forwards the photo to the vision service
  (`POST /v1/extract/identity`, service principal signed with `PRINCIPAL_SIGNING_KEY`) and returns the
  editable fields; nothing is stored until the sheet is saved.
- Sheet lifecycle: `draft → awaiting_signature → pending_approval → checked_out → partially_returned → returned` (+ `cancelled`; electronic signature through `signatures`).
  1. Create (`borrowing.sheet.create`): borrower, site, item IDs (validated against inventory
     `GET /v1/inventory/items/:id` with the forwarded principal; items must be `available`), due date,
     purpose, project_id optional. A draft may have no items yet (photos uploaded for QR detection first);
     submitting requires at least one item (`422`, field `item_ids: required`).
  2. Checkout photos: file IDs uploaded through the files service with owner `atl:borrowing:<site>:sheet/<id>`
     (the borrower and the creator are authorized by the borrowing files delegate, see Files service);
     `POST /v1/borrowing/sheets/:id/detect-items` sends photos to vision `/v1/detect/qr`, resolves codes via
     inventory `GET /v1/inventory/resolve/:code` and returns suggested items (always editable).
  3. Signature: SVG/PNG drawn on screen, stored as a file of the sheet; signed_at + signer name.
  4. Approval (`borrowing.sheet.approve`): a member approves; a member borrower may approve their own sheet.
     Approval moves to `checked_out` and publishes `borrowing.sheet.checked_out` {sheet_id, site_id, item_ids}.
  5. Return: per-item return (partial allowed) with return photos and condition notes; publishes
     `borrowing.sheet.items_returned` {sheet_id, item_ids}; when all returned → `returned`.
- Reminders: lease job sends `borrowing.reminder.due_soon` / `borrowing.reminder.overdue` events (consumed by
  notifications later) when the borrower has a usable contact; configurable offsets.
- Retention (security.md): ID photo deleted 1 day after complete return (lease job, `BORROWING_ID_PHOTO_RETENTION`);
  name + birth date archived; external person identity kept while any sheet is unresolved (legitimate interest);
  archive retention configurable (default 5 years) then crypto-shred.
- Access: `borrowing.identity.read` (sensitive, step-up) to view ID data/photo, every access audited.
  Lists filtered with Lookup scope; own sheets always visible to the member borrower.
- ARNs: `atl:borrowing:<site>:sheet/<id>`, `atl:borrowing:*:person/<id>`.
- Events: `borrowing.sheet.v1` (created, approved, checked_out, items_returned, returned, cancelled),
  `borrowing.person.v1`, `borrowing.reminder.v1`.
