---
title: signatures
description: Electronic signature through Documenso. Owner services send their PDF, the signed copy and its certificate are archived in S3.
---

# signatures

**Role**: the only client of [Documenso](https://documenso.com) (self-hosted, AGPL, image unmodified). An
owner service (borrowing, members) generates a PDF, sends it with its signers and field positions, and gets
back one signing token per signer. Once everyone has signed, `signatures` copies the signed PDF and the
signing certificate to the [files](./files.md) service, attached to the owner resource, publishes an event,
then deletes the document from Documenso. S3 is the system of record.

**Limits**: no public API, no permission of its own: the owner service authorizes its users and only hands
the signing token to people allowed to sign. Signer names and e-mails are never stored here (Documenso
keeps them until the document is archived). No e-mail is ever sent (`distributionMethod: NONE`).

Decision record: `docs/specs/decisions/2026-12-18-electronic-signature.md`.

```mermaid
sequenceDiagram
  participant O as owner (borrowing)
  participant S as signatures
  participant D as Documenso
  participant F as files
  participant W as web
  O->>S: POST /internal/v1/envelopes (PDF, signers, fields)
  S->>D: envelope/create + envelope/distribute (NONE)
  S-->>O: envelope (tokens, signing URLs)
  O-->>W: signing token (authorized users only)
  W->>D: embedded signing (/embed/sign/<token>) or QR code on the signer's phone
  D->>S: webhook DOCUMENT_COMPLETED (X-Documenso-Secret)
  S->>D: GET envelope (trusted state), download signed PDF + certificate
  S->>F: upload, owner = sheet ARN
  S-->>O: Kafka signatures.envelope.completed (file IDs)
  S->>D: envelope/delete
```

## Internal API

Reserved to service principals (`X-Atl-Principal` of kind `service`); never routed by the gateway. The owner
ARN must belong to the calling service (`atl:borrowing:...` for `borrowing`), and an envelope is only
visible to the service that created it.

| Route | Purpose |
|---|---|
| `POST /internal/v1/envelopes` | Create and distribute. Body below; `201` with the envelope. |
| `GET /internal/v1/envelopes/{id}` | Read (status, signers, archived file IDs). |
| `POST /internal/v1/envelopes/{id}/cancel` | Withdraw a pending envelope (idempotent). |
| `POST /internal/v1/envelopes/{id}/sync` | Refresh now from Documenso, e.g. when the signing page reported a completion. |
| `POST /hooks/documenso` | Documenso webhook (shared secret). Answers `202`, refreshes in the background. |

```json
{
  "owner": "atl:borrowing:paris:sheet/01J…",
  "parents": ["atl:settings:paris:site/paris"],
  "kind": "borrowing_sheet",
  "title": "Fiche d'emprunt 01J…",
  "language": "fr",
  "redirect_url": "https://intranet.example.org/sign/done",
  "document": "<base64 PDF>",
  "signers": [
    {"name": "Ada Lovelace", "email": "", "fields": [
      {"type": "SIGNATURE", "page": 1, "x": 10, "y": 80, "width": 35, "height": 8},
      {"type": "DATE", "page": 1, "x": 55, "y": 82, "width": 25, "height": 4}
    ]}
  ]
}
```

Field positions are percentages of the page (0–100); types `SIGNATURE` (one required per signer), `NAME`,
`DATE`, `INITIALS`. Up to 5 signers (signing order = list order), 20 fields each, 10 MiB per PDF.

The answer lists `signers[].token` and `signers[].signing_url`: the token is a bearer secret allowing to sign,
the URL gives the Documenso host for embedding (`@documenso/embed-react`, `EmbedSignDocument`).

## Events

Topic `signatures.envelope.v1`, key = envelope ID, data = identifiers only:
`envelope_id`, `owner`, `kind`, `site`, `status`, `signed_count`, `signer_count`, `signed_file_id`,
`certificate_file_id`, `completed_at`.

| Type | When |
|---|---|
| `signatures.envelope.created` | Envelope distributed. |
| `signatures.envelope.signed` | A signer signed, others remain. |
| `signatures.envelope.completed` | Everyone signed; documents archived (`signed_file_id`, `certificate_file_id`). |
| `signatures.envelope.rejected` | A signer declined. |
| `signatures.envelope.cancelled` | Withdrawn by the owner, or deleted in Documenso. |

Files have purposes `signed_document` and `signature_certificate`; the files service checks reads against
the owner resource (`<service>.<type>.read`).

## Reliability

- The webhook body is never trusted: it only names the Documenso envelope to read again through the API.
- A per-envelope lock (`lock_until`, 3 min) serializes webhook and job; archive failures keep the envelope
  pending and are retried.
- The leased job (`SIGNATURES_SYNC_INTERVAL`, 5 min) refreshes pending envelopes unchanged for
  `SIGNATURES_SYNC_AFTER` (10 min) and retries Documenso deletions.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `HTTP_ADDR` / `METRICS_ADDR` | `:8097` / `:9197` | Listeners. |
| `MONGO_URI`, `MONGO_DATABASE` | `signatures` | Envelope store, outbox, job lease. |
| `KAFKA_BROKERS` | | Event relay. |
| `PRINCIPAL_PUBLIC_KEY`, `PRINCIPAL_SIGNING_KEY` | required | Verify callers; sign the uploads to files. |
| `FILES_URL` | `http://localhost:8084` | Archive. |
| `DOCUMENSO_URL` | `http://localhost:3005` | Internal Documenso base URL. |
| `DOCUMENSO_API_TOKEN` | required | Team API token (`api_…`). |
| `DOCUMENSO_WEBHOOK_SECRET` | required, ≥ 24 chars | Secret configured on the Documenso webhook. |
| `SIGNATURES_DELETE_AFTER_ARCHIVE` | `true` | Delete documents from Documenso once archived. |
| `SIGNATURES_MAX_DOCUMENT_BYTES` | 10 MiB | PDF size limit. |
| `SIGNATURES_SYNC_INTERVAL`, `SIGNATURES_SYNC_AFTER` | `5m`, `10m` | Reconciliation job. |

## Local setup

The compose profile `signing` runs Documenso (`http://localhost:3005`) and `signatures`. As in production,
Documenso uses its own database on the shared Postgres (created by `documenso-db-init`), BullMQ queues on
Valkey, the `documenso` Garage bucket, Mailpit for e-mails and a self-signed development certificate
(`dev/documenso/dev-cert.p12`). SSO is optional in development (`DOCUMENSO_OIDC_WELL_KNOWN`, Keycloak client
`documenso` of the dev realm).

1. `docker compose --profile apps --profile signing up -d documenso` and open `http://localhost:3005`.
2. Sign up; the verification e-mail arrives in Mailpit (`http://localhost:8025`).
3. Team settings → **API tokens**: create a token without expiry, put it in `.env` as `DOCUMENSO_API_TOKEN`.
4. Team settings → **Webhooks**: URL `http://signatures:8097/hooks/documenso`, events
   `DOCUMENT_SIGNED`, `DOCUMENT_COMPLETED`, `DOCUMENT_REJECTED`, `DOCUMENT_CANCELLED`, secret
   `dev-only-documenso-webhook-secret` (or your `DOCUMENSO_WEBHOOK_SECRET`).
5. `docker compose --profile apps --profile signing up -d signatures`.

Production bootstrap (Keycloak SSO, SMTP, Secrets): see the chart README, "Electronic signature".
