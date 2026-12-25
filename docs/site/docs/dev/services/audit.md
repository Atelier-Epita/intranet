---
title: audit
description: Writes audit records to immudb and serves them, with cryptographic verification.
---

# audit

Stores every record of `audit.records.v1` in immudb and serves a read-only API. Records hold identifiers only; the
services that produce them are responsible for it. They are never changed or deleted, even after an erasure, except
the address of the actor, kept apart in MongoDB for `AUDIT_IP_RETENTION`.

OpenAPI: [audit](/dev/api/audit).

## Permissions

`audit.record.read` to read the log. Signed-in users read the records of their own actions without it, never with an API key.

| Route | Behaviour |
|---|---|
| `GET /v1/audit/records` | Newest first; exact filters `actor_id`, `resource`, `action`, and a period |
| `GET /v1/audit/records/{id}` | One record, verified against the immudb state: `verified: true`, or 409 `audit_verification_failed` |
| `GET /v1/audit/me/records` | What the caller and their API keys did, newest first. IDs of other people read `*`, `refs` is left out |

## Writing

Services build records with `pkg/audit` and publish them with their [outbox](../architecture/cqrs.md). The consumer
ignores a record it already has, skips a malformed one, and sends a record immudb refused 5 times to
`audit.records.v1.dlq`.

## Verification

The last state proven by immudb is kept in MongoDB, so a restart does not trust whatever immudb then answers: a history
that no longer contains it fails the verification. The service refuses to start on another immudb server than the one
it verified. After a wanted rebuild, delete the document of the database from `immudb_state`.

With `IMMUDB_SERVER_PUBLIC_KEY`, the state must also be signed by the server (`immudb --signingKey`).

## Data

One immudb table, with an index on `actor_id`, `owner_id`, `resource` and `action`:

| Column | Content |
|---|---|
| `id`, `time` | ULID and UTC date |
| `service`, `action`, `outcome` | For example `files`, `files.file.upload`, and `success`, `denied` or `failure` |
| `resource` | ARN |
| `actor_kind`, `actor_id`, `owner_kind`, `owner_id` | Caller, and owner of the API key |
| `admin_mode`, `request_id`, `trace_id` | Context of the request |
| `ip` | Empty; only set in the records older than `record_ips` |
| `refs` | JSON of related IDs |

Database `audit` of MongoDB:

| Collection | Content |
|---|---|
| `record_ips` | Address of the actor by record ID, deleted by a TTL index; not covered by the verification |
| `immudb_state` | Last verified state |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `IMMUDB_ADDRESS`, `IMMUDB_PORT` | `localhost`, `3322` | immudb |
| `IMMUDB_USER`, `IMMUDB_PASSWORD` | `immudb`, required | Credentials |
| `IMMUDB_DATABASE` | `defaultdb` | Database |
| `IMMUDB_SERVER_PUBLIC_KEY` | empty | PEM public key of the server, or its file; checks the signature of its state |
| `IMMUDB_TLS`, `IMMUDB_CA_FILE` | `false`, empty | TLS, see [Quick start](../quick-start.md#environment-variables) |
| `AUDIT_IP_RETENTION` | `8760h` | How long the address of an actor is kept |
