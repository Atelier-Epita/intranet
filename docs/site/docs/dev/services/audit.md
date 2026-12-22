---
title: audit
description: Writes audit records to immudb and serves them, with cryptographic verification.
---

# audit

Stores every record of `audit.records.v1` in immudb and serves a read-only API. Records hold identifiers only; the
services that produce them are responsible for it. They are never changed or deleted, even after an erasure.

OpenAPI: [audit](/dev/api/audit).

## Permissions

`audit.record.read` for both routes.

| Route | Behaviour |
|---|---|
| `GET /v1/audit/records` | Newest first; exact filters `actor_id`, `resource`, `action`, and a period |
| `GET /v1/audit/records/{id}` | One record, verified against the immudb state: `verified: true`, or 409 `audit_verification_failed` |

## Writing

Services build records with `pkg/audit` and publish them with their [outbox](../architecture/cqrs.md). The consumer
ignores a record it already has, skips a malformed one, and sends a record immudb refused 5 times to
`audit.records.v1.dlq`.

## Data

One immudb table, with an index on `actor_id`, `resource` and `action`:

| Column | Content |
|---|---|
| `id`, `time` | ULID and UTC date |
| `service`, `action`, `outcome` | For example `files`, `files.file.upload`, and `success`, `denied` or `failure` |
| `resource` | ARN |
| `actor_kind`, `actor_id`, `owner_kind`, `owner_id` | Caller, and owner of the API key |
| `admin_mode`, `ip`, `request_id`, `trace_id` | Context of the request |
| `refs` | JSON of related IDs |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `IMMUDB_ADDRESS`, `IMMUDB_PORT` | `localhost`, `3322` | immudb |
| `IMMUDB_USER`, `IMMUDB_PASSWORD` | `immudb`, required | Credentials |
| `IMMUDB_DATABASE` | `defaultdb` | Database |
| `IMMUDB_STATE_DIR` | empty | Folder of the client's verification state |
