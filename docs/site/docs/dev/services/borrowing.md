---
title: borrowing
description: Borrowing sheets, external borrowers and their identity data, signature, returns, reminders and retention.
---

# borrowing

Replaces the paper sheets: borrowers, items, signature, approval, returns and reminders. It keeps the identity data
of external borrowers, encrypted. The status of the items belongs to [inventory](./inventory.md).

OpenAPI: [borrowing](/dev/api/borrowing).

## Permissions

| Action | Permission |
|---|---|
| Read a sheet, refresh its signature | `borrowing.sheet.read`, or approvers |
| Create | `borrowing.sheet.create`; for an external borrower, also `borrowing.person.manage` |
| Edit, submit, sign, return, cancel, detect items | `borrowing.sheet.update` |
| Approve | `borrowing.sheet.approve`, or the member who borrows; never an API key |
| Every sheet, CSV export | `borrowing.sheet.read_all` (elevated) |
| External borrowers, identity extraction | `borrowing.person.manage` |
| Identity data and ID photo | `borrowing.identity.read` **and** a passkey step-up under 15 minutes; audited, never cached |

The borrower (a member) and the creator of a sheet may read and update it without a permission.

## Life of a sheet

| Status | Reached by |
|---|---|
| `draft` | Creation. Items must be available, on the site, and on no other active sheet |
| `awaiting_signature` | `submit`: at least one item, a future due date, an ID photo for an external borrower |
| `pending_approval` | The borrower signed |
| `checked_out` | `approve`: items are checked again, one approval at a time |
| `partially_returned`, `returned` | `returns`, with photos and a condition note |
| `cancelled` | Before the checkout |

- A sheet holds 100 items and 20 photos per list; it is due within 366 days.
- **Signature**: the service renders a PDF and sends it to [signatures](./signatures.md).
  `GET /v1/borrowing/sheets/{id}/signing` gives the token and QR code of the borrower. A refused or withdrawn
  signature puts the sheet back in `draft`.
- **Detection**: `detect-items` sends photos to [vision](./vision.md) and resolves the codes with inventory. The
  result is only a suggestion.

## External borrowers

A person is `active`, then `archived`, then `erased`.

| Data | Protection |
|---|---|
| Names, birth date, contact | Sealed with the key of the person |
| ID photo | Sealed, in the bucket `BORROWING_IDENTITY_BUCKET`; decrypted only to be shown |
| Search | Blind index on the name |

When the last sheet of a person is returned or cancelled, two delays start: the photo and contact are deleted after
`BORROWING_ID_PHOTO_RETENTION`, and the key is destroyed after `BORROWING_ARCHIVE_RETENTION`. A new sheet stops them.

The erasure of a member waits until they have returned everything.

## Jobs

They run every `BORROWING_JOB_INTERVAL`: `borrowing-reminders`, `borrowing-erasures`, `borrowing-settle` (starts the
delays), `borrowing-archive`, `borrowing-shred`. Each reminder is sent once per sheet, when the borrower has a
contact.

## Events and audit

| Topic | Content |
|---|---|
| out `borrowing.sheet.v1`, `borrowing.person.v1`, `borrowing.reminder.v1` | IDs, dates; names always sealed |
| out `audit.records.v1` | Every write, extraction, identity read and export |
| in `members.member.v1` | `erased` |
| in `signatures.envelope.v1` | `completed`, `rejected`, `cancelled` |

## Data

Database `borrowing`: `sheets`, `persons`, `member_erasures` (waiting), `events`, `data_keys`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | empty | Calls to vision and signatures; required in production |
| `INVENTORY_URL`, `FILES_URL`, `VISION_URL`, `SIGNATURES_URL` | localhost ports | Services |
| `BORROWING_SIGNED_REDIRECT_URL` | empty | Page shown after signing; `{id}` is the sheet |
| `BORROWING_IDENTITY_BUCKET` | `atelier-identity` | Bucket of the ID photos |
| `BORROWING_SEARCH_KEY` | derived from `CRYPTO_KEK` | Blind index key, base64 of 32 bytes; required with Barbican |
| `BORROWING_MAX_PHOTO_BYTES` | `10485760` | Largest photo |
| `BORROWING_ID_PHOTO_RETENTION` | `24h` | Photo and contact deletion |
| `BORROWING_ARCHIVE_RETENTION` | `43800h` (5 years) | Identity deletion |
| `BORROWING_REMINDER_DUE_SOON`, `BORROWING_REMINDER_OVERDUE_AFTER` | `24h`, `1h` | Reminders |
| `BORROWING_JOB_INTERVAL` | `15m` | Jobs |

It also needs the S3 and KEK variables.
