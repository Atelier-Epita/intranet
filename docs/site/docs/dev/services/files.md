---
title: files
description: Attachments of every module — access rules, upload pipeline, downloads and purge.
---

# files

Stores the attachments of every module in S3 and gives short-lived download URLs. A file belongs to an **owner
resource**, named by its ARN. ID photos of borrowers are not stored here but, encrypted, in
[borrowing](./borrowing.md). There is no antivirus scan.

OpenAPI: [files](/dev/api/files).

## Permissions

| Action | Permission on the owner |
|---|---|
| List, read, download | `<service>.<type>.read`; `projects.file.read` for a project |
| Upload, delete | `<service>.<type>.update`; `projects.file.write` for a project |
| List the files one sent (`/v1/files/me/uploads`) | None: signed-in user, never an API key. No owner ID; no name when the file may be about someone else |

The permission is checked on the owner and its site. When it is refused, files asks the service that owns the
resource (`POST <delegate>/internal/v1/attachments/authorize`, with the caller's principal). That service loads the
resource and decides with its real project. For events, production items and borrowing sheets, whose rule is stricter, that service
always decides and the permission alone is not enough. The `parents` sent by a caller are stored and forwarded, but
never give access.

| Delegate | Owner | Rule |
|---|---|---|
| members | `member` | Read: any signed-in user. Write: the member |
| members | `document` | Read: any signed-in user. Write: `members.document.manage` |
| members | `member/<id>/signature` | Read: the member, or `members.document.manage`. Write: signatures only |
| inventory | `item` | Permission on the item, with its project |
| inventory | `issue` | Read: reporter, or reader of the item. Write: reporter, `inventory.issue.handle`, or `inventory.issue.report` while open |
| events | `event` | Permission on the event; a private event also needs its full view |
| borrowing | `sheet` | Read: readers of the sheet. Write: borrower and creator until the sheet is returned or cancelled, then `borrowing.sheet.update`. Delete: the uploader of a photo, while the sheet is a draft |
| borrowing | `sheet/<id>/signature` | Read: readers of the sheet, or `borrowing.identity.read` once the borrower is erased. Write: the signatures service, or borrowing itself. Delete: borrowing only |
| projects | `project` | Read: members. Write: owner |
| projects | `item` | Permission on the production item, with its project |
| finance | `quote`, `invoice` | Permission on the document, with its project |
| finance | `expense`, `purchase` | Requester while editable, or approver; purchases are also read with `finance.purchase.read` |
| devices | `device` | Read: `devices.device.read`. Write: `devices.file.manage`, also held through a project of the site |
| sales | `order` | Read: `sales.order.read`, or `projects.item.read` on the project of the order. Write: `sales.order.update` |
| sales | `item` | Files of the items made before `projects` owned the production: same rule as a production item |

The body is `{"owner", "parents", "action"}`, with `action` `read` or `write`. Deleting a file of a borrowing sheet, of
its signatures, of an invoice, a quote or a purchase is always decided by the delegate: it receives the action `delete`
and the file. Other deletions are asked as `write`.

`"file": {"id", "purpose", "uploaded_by"}` names the file read or deleted; an upload only has its purpose, and a list has no
`file`.

A delegate answers 204 to allow; 401, 403 and 404 refuse; anything else gives a 503.

## Upload

1. One `file` part up to `FILES_MAX_BYTES`, an `owner`, optional `parents` and `purpose`.
2. The type is detected from the bytes; the extension only helps for formats without a signature.
3. The result is stored in S3, then the metadata, the event and the audit record in one transaction.

| Format | Stored as |
|---|---|
| jpeg, png, gif, webp, heic | webp without metadata, plus a thumbnail; a gif keeps its first frame |
| svg | Cleaned with an allow-list: no script, link, animation or external reference |
| pdf, csv, txt, xml | Unchanged (xml is served as text) |
| pes, dst, jef, exp (embroidery) | Unchanged |
| stl, obj, 3mf, step (3D) | Unchanged |

Other types answer 415, and an image above `FILES_MAX_PIXELS` 413.

## Download and deletion

- `GET /v1/files/{id}/url?variant=original|thumb` returns a presigned URL valid for `FILES_URL_TTL`.
- Services read the original through `GET /internal/v1/files/{id}/content`, with the rights of their caller: the
  presigned URLs lead to the public address of S3, which they may not reach.
- A deleted file answers 404 at once; the job `files-purge` removes its objects after `FILES_PURGE_DELAY`.
- The files of an erased member are deleted, with those of its sub-resources (signed copies). Deleting any other owner leaves its files in place.

## Events and audit

| Topic | Content |
|---|---|
| out `files.file.v1` | `uploaded`, `deleted`: IDs, type, size, never the name |
| out `audit.records.v1` | `files.file.upload`, `delete`, `purge` |
| in `members.member.v1` | `erased` |

## Data

Database `files`: `files`, `outbox`, `locks`. Bucket `FILES_BUCKET`, private, with keys
`<service>/<site>/<type>/<owner>/<file>/<variant>`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `FILES_BUCKET` | `atelier-files` | Bucket |
| `FILES_MAX_BYTES` | `20971520` | Largest upload |
| `FILES_MAX_IMAGE_DIMENSION`, `FILES_THUMB_DIMENSION` | `2560`, `320` | Longest side of an image and its thumbnail |
| `FILES_MAX_PIXELS` | `50000000` | Largest decoded image |
| `FILES_CONVERT_WORKERS` | `2` | Conversions at the same time |
| `FILES_URL_TTL` | `5m` | Life of a download URL |
| `FILES_PURGE_DELAY`, `FILES_PURGE_INTERVAL` | `24h`, `15m` | Purge |
| `FILES_DELEGATES` | empty (all eight in compose) | `service=url,…` |
| `FILES_DELEGATE_TIMEOUT` | `3s` | Wait for a delegate |

It also needs the S3 variables.

:::note Building
Go services are built with `CGO_ENABLED=0 -tags nodynamic`. Without the tag, the image codecs need a dynamic loader
that the runtime image does not have.
:::
