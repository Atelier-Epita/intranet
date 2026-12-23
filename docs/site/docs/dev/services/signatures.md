---
title: signatures
description: Electronic signature through Documenso, with the signed copy archived in S3.
---

# signatures

The only client of [Documenso](https://documenso.com), which is self-hosted. A service sends a PDF with its signers
and gets one signing token each. When everyone has signed, the signed PDF and its certificate are archived in
[files](./files.md), then deleted from Documenso.

It has no public API and no permission: the owner service decides who gets a token. Names and e-mails of signers are
not stored here, and no e-mail is sent. Decision: `docs/specs/decisions/2026-12-18-electronic-signature.md`.

## Internal API

Only for services; each one sees its own envelopes.

| Route | Use |
|---|---|
| `POST /internal/v1/envelopes` | Create and open to signature |
| `GET /internal/v1/envelopes/{id}` | Status, signers, archived files |
| `POST /internal/v1/envelopes/{id}/cancel` | Withdraw |
| `POST /internal/v1/envelopes/{id}/sync` | Read the state in Documenso now |
| `POST /hooks/documenso` | Webhook of Documenso, with a shared secret |

| Field of an envelope | Content |
|---|---|
| `owner`, `parents` | ARN of the resource, which must belong to the calling service, and its parents |
| `kind`, `title`, `language` | For example `borrowing_sheet`, `member_document` |
| `redirect_url` | Page shown after signing |
| `document` | PDF in base64, up to `SIGNATURES_MAX_DOCUMENT_BYTES` |
| `signers[]` | Up to 5, in signing order: `name`, `email` (may be empty), `fields[]` (up to 20) |
| `fields[]` | `type` (`SIGNATURE`, at least one per signer, `NAME`, `DATE`, `INITIALS`, `TEXT`), `page`, and `x`, `y`, `width`, `height` in percent of the page; `label` (required for `TEXT`: what the signer must type) and `font_size` (8–96) |

The answer gives a `token` and a `signing_url` per signer. The token is enough to sign: give it only to that person.

## Reliability

The webhook is never trusted: it only says which envelope to read again. A job (`SIGNATURES_SYNC_INTERVAL`) refreshes
the envelopes that stopped moving and retries the archive and the deletions.

## Events

`signatures.envelope.v1`, with identifiers only (`owner`, `kind`, `status`, `signed_file_id`,
`certificate_file_id`…):

| Event | When |
|---|---|
| `created`, `signed` | Open; one signer signed and others remain |
| `completed` | Everyone signed and the files are archived |
| `rejected`, `cancelled` | A signer refused; withdrawn, or deleted in Documenso |

## Data

Database `signatures`: `envelopes`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Uploads to files |
| `FILES_URL` | `http://localhost:8084` | Archive |
| `DOCUMENSO_URL` | `http://localhost:3005` | Documenso |
| `DOCUMENSO_API_TOKEN` | required | Token of the Documenso team |
| `DOCUMENSO_WEBHOOK_SECRET` | required | At least 24 characters |
| `SIGNATURES_DELETE_AFTER_ARCHIVE` | `true` | Delete from Documenso once archived |
| `SIGNATURES_MAX_DOCUMENT_BYTES` | `10485760` | Largest PDF |
| `SIGNATURES_SYNC_INTERVAL`, `SIGNATURES_SYNC_AFTER` | `5m`, `10m` | Refresh job, age of the envelopes it reads |

## Local setup

1. `docker compose --profile apps --profile signing up -d documenso`, then open `http://localhost:3005`.
2. Sign up; the e-mail arrives in Mailpit (`http://localhost:8025`).
3. In the team settings, create an API token without expiry and set it as `DOCUMENSO_API_TOKEN`.
4. Create a webhook to `http://signatures:8097/hooks/documenso` for `DOCUMENT_SIGNED`, `DOCUMENT_COMPLETED`,
   `DOCUMENT_REJECTED` and `DOCUMENT_CANCELLED`, with the secret `dev-only-documenso-webhook-secret`.
5. `docker compose --profile apps --profile signing up -d signatures`.

For production, see "Electronic signature" in `deploy/helm/intranet/README.md`.
