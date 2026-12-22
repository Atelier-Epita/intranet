---
title: members
description: Member profiles, Workspace and Keycloak provisioning, departure and erasure, statuses, terms, mandates, trainings and history.
---

# members

**Role**: owns the member profiles. It provisions every new member a Google Workspace account and a Keycloak
user linked to that Google identity (the Keycloak ID is the member ID), handles departures, crypto-shredding
erasure, customisable statuses, yearly membership terms, board mandates, trainings and the member timeline.
The member aggregate and training data are event sourced (see [CQRS](../architecture/cqrs.md)).

**Limits**: no authentication (the gateway does it) and no authorization decision (it asks
[authz](./authz.md)). It never deletes Workspace accounts, only suspends them. Trainings are indicative: nothing
locks a tool. History entries for projects and events are **not implemented** yet (sources are pluggable).

## Provisioning

`POST /v1/members` (and each CSV import line) runs these steps, recorded in a `provisionings` document whose PII
is sealed with its own key (subject `provisioning:<id>`):

1. Choose the address `first.last@GOOGLE_DOMAIN` (accents folded, other characters dropped; `membre` if the
   first name is empty), then `first.last2`, `first.last3`… up to 20, skipping addresses used in MongoDB or in
   Workspace. Otherwise `409 workspace_email_unavailable`.
2. Create the Workspace user (random initial password, change required at next login, personal e-mail as
   recovery address). An existing account with the same address is reused.
3. Create the Keycloak user (username = e-mail, e-mail verified, no password) and link it to the Google identity
   (`KEYCLOAK_GOOGLE_IDP_ALIAS`). Both are idempotent.
4. Create the member (event `members.member.created`, source `provisioning`), open the current term, delete the
   provisioning record and shred its key.

Success returns `201` with the member and `workspace_initial_password` (shown once). A failed step returns
`202` with the provisioning (`state: provisioning_failed`, `error`: `workspace_failed`, `keycloak_failed`,
`keycloak_link_failed` or `store_failed`, `attempts`); `POST /v1/members/provisionings/:id/retry` resumes after
the completed steps. Without `GOOGLE_*` / `KEYCLOAK_*` settings, logging fakes are used (refused in production).

Members can also appear without provisioning: a minimal profile is created at first login (source
`first_login`, names from Keycloak) by the `gateway.session.created` consumer, or by `GET /v1/members/me` if it
comes first (`Membre #<8 chars>` when Keycloak does not know the user; the consumer skips them), and `POST /v1/members/sync/:id` creates
or refreshes a member from its Keycloak account (source `sync`). The Workspace address is only kept when it
belongs to `GOOGLE_DOMAIN`.

## Onboarding

Every new member (any source) starts with `onboarding_required`. While it is set, the web app replaces its private
pages by the onboarding form (checked once per visit). `PUT /v1/members/me/onboarding` saves first and last name,
personal e-mail, phone (all required) and the optional photo, then clears the flag; it answers
`409 onboarding_not_required` otherwise, so names stay read-only outside the onboarding.
`POST /v1/members/:id/onboarding` (`members.member.update`) sets the flag again. Both are recorded as
`members.member.updated` (field `onboarding_required`). The Discord link comes last and is only required by the web app, when the
integration is enabled and reachable: the form is first saved with `draft: true`, which keeps the flag set.

**Profile photos (files delegate)**: `avatar_key` is the ID of a file owned by `atl:members:*:member/<id>`. Through
`POST /internal/v1/attachments/authorize`, users write files on their own profile and any user reads them: never
attach a confidential file to this owner.

## Profile and privacy

- Validation: names 1–64 characters, display name ≤ 64, pronouns ≤ 32, locale `fr`/`en` (default `fr`),
  `YYYY-MM-DD` birth date after 1900 and in the past, poles among `tech`, `bike`, `textile`, `mechanics`,
  `printing_3d`, `communication`, at most 20 site IDs matching `^[a-z0-9][a-z0-9_-]{0,63}$`.
- Private fields (`personal_email`, `phone`, `birth_date`) are sealed at rest and returned only to the member
  or with `members.member.read_private` (`?private=true`, audited). Writes on another member (create, patch,
  retry, sync...) never return them: in code, commands return `ViewOf`, and `PrivateView` is kept for those reads
  and the exports. Names, pronouns and the Workspace address
  are stored in clear in the state document (search index) but sealed in events. See
  [encryption](../architecture/encryption.md).
- An API key is not its owner: rights on one's own profile are for signed-in users. A key gets its owner's public
  profile from `/v1/members/me`, and needs the matching scopes for anything else; the GDPR export and the
  onboarding form are refused.
- A member may patch their own profile except `first_name`, `last_name`, `poles`, `site_ids` (needs
  `members.member.update`).
- Search (`q`): up to 5 accent-folded word prefixes, all required, matched against `search_terms`.
- Directory: `GET /v1/members/directory?q=&ids=` returns only `id`, `display_name` and `avatar_key` of
  non-deleted, non-erased members, for pickers and invitee names (event invitations). Any authenticated user
  may call it without a grant; API keys and services need `members.member.read` and only see their read
  scope. `ids` is a comma list (max 100); pages are capped at 50. Not audited (no sensitive field).
- `GET /v1/members/me/export`: GDPR export of the caller (profile, terms, mandates, trainings without
  validator IDs, history), `my-data.json`, audited.

## Departure and erasure

| Step | Trigger | Effect |
|---|---|---|
| Departure | `DELETE /:id` (`members.member.delete`) | Workspace suspended, Keycloak user disabled, `deleted_at` and `purge_at = now + MEMBER_PURGE_DELAY`; hidden from lists |
| Restore | `POST /:id/restore` (`members.member.delete`) | Accounts reactivated, dates cleared; refused once erased |
| Erasure | purge job, or `DELETE /:id?force=true` (`members.member.force_delete`) | Workspace suspended (if still active), Keycloak user deleted, member key shredded, state replaced by a stub `Ancien membre #<8 chars>` |

The stub keeps ID, status and dates so other services' references still resolve. Terms, mandates, trainings
and role history are kept (no PII). Event `members.member.erased` carries `forced`; authz consumes it.
Provider errors return `503 unavailable` and nothing changes.

## Membership

- **Statuses**: customisable (`key` matching `^[a-z][a-z0-9_]{1,31}$`, immutable; `label`, `label_en`,
  `auto_renew`, `position`). Seeded at startup if missing: `active`, `board`, `honorary` (auto-renew),
  `alumni`, `inactive`. A status assigned to a member cannot be deleted (`409 status_in_use`). New members get
  `MEMBER_DEFAULT_STATUS`.
- **Terms**: one per member and school year (starting `MEMBERSHIP_TERM_START_MONTH`), with the status and a
  source `join` or `renewal`. Opened at creation; never removed.
- **Mandates**: board positions (`position` ≤ 64, `starts_on`, optional `ends_on` ≥ `starts_on`, `YYYY-MM-DD`).
- **Trainings**: types (name, description, tool and category IDs referencing inventory, `validity_days`
  0–3650 with 0 = no expiry, optional site). Deleting a type is a soft delete. One validation per member and
  type; validating again renews it; `validated_at` may be back-dated but not in the future.
  `GET /trainings/expiring?within=720h` lists active validations expiring soon (default 30 days, max 366 days).
- **History**: `GET /:id/history` merges member events (`member_created`, `profile_updated`, `status_changed`,
  `member_deleted`, `member_restored`, `member_erased`), terms, mandates, training validations/revocations and
  role assignments (`role_assigned`, `role_unassigned`), newest first, at most 1000 items per source.
- **Bulk**: `POST /bulk` applies `update` (status, poles, site IDs), `delete` or `restore` to up to 200 IDs,
  authorizing and reporting each member separately.
- **CSV**: import and export, see [CSV formats](../csv-formats.md).

## Scheduled jobs

Both run on every replica, guarded by a MongoDB lease (`locks` collection) so only one executes at a time.

| Job | Interval | Work |
|---|---|---|
| `members-purge` | `MEMBER_PURGE_INTERVAL` | Erase up to 500 members whose `purge_at` has passed |
| `members-renewal` | `MEMBERSHIP_RENEWAL_INTERVAL` | Open the current term of non-deleted members whose status has `auto_renew` (idempotent) |

## Dependencies

- Services: **authz** (ConnectRPC `Check`, `LookupResources` through `authzclient`).
- Infrastructure: MongoDB (replica set, transactions), Kafka, Google Workspace Admin SDK (Directory API,
  domain-wide delegation), Keycloak Admin REST API (client credentials), KEK source (env or OpenStack Barbican).
- Libraries: `authzclient`, `cryptox`, `csvx`, `eventstore`, `outbox`, `lease`, `kafkax`, `mongox`, `httpx`,
  `pagination`, `principal`, `problem`, `audit`, `arn`, `ids`, `config`, `logging`, `telemetry`
  (see [libraries](../libraries.md)).

## Inputs and outputs

| Kind | Name | Notes |
|---|---|---|
| HTTP | `/v1/members/*` | profiles, provisionings, statuses, terms, mandates, trainings, history, bulk, CSV; [API reference](/dev/api/members) |
| RPC out | `authz.v1.AuthzService/Check`, `LookupResources` | every decision; list scopes |
| HTTP out | Google Admin SDK, Keycloak Admin API | provisioning, suspension, erasure |
| Kafka out | `members.member.v1` | `created`, `updated` (changed `fields`), `status_changed`, `deleted` (`purge_at`), `restored`, `erased` (`forced`); PII values sealed |
| Kafka out | `members.training.v1` | `type_created`, `type_updated`, `type_deleted`, `validated`, `revoked` (IDs and dates only) |
| Kafka out | `audit.records.v1` | `members.member.create/update/status_change/delete/restore/erase`, `members.member.read_private`, `members.member.export`, `members.member.gdpr_export`, `members.provisioning.create/retry`, `members.status.create/update/delete`, `members.term.create`, `members.mandate.create/update/delete`, `members.training.create/update/delete/validate/revoke` |
| Kafka in | `authz.assignment.v1` | `created` / `deleted` for user subjects → `role_history` (consumer group `members`) |
| Kafka in | `gateway.session.v1` | `created` → missing member profile (consumer group `members-login`) |

Events and audit records are written to the outbox in the same transaction as the state and relayed to Kafka
(see [Kafka](../architecture/kafka.md)). Event key = aggregate ID.

## Data (MongoDB, database `members`)

| Collection | Content | Indexes |
|---|---|---|
| `members` | member state: names, display name, `workspace_email`, `workspace_user_id`, sealed private fields, pronouns, locale, poles, site IDs, status, avatar key, `search_terms`, `deleted_at`, `purge_at`, `erased_at`, version | `workspace_email` unique (partial), `purge_at` (partial), (`search_terms`, `_id`), (`status`, `_id`), (`poles`, `_id`), (`site_ids`, `_id`), (`deleted_at`, `_id`) |
| `provisionings` | pending / failed creations: sealed PII and initial password, step IDs, error, attempts | `workspace_email` unique |
| `statuses` | statuses | `key` unique |
| `membership_terms` | member ID, year, bounds, status, source | (`member_id`, `year`) unique, (`year`, `_id`) |
| `mandates` | member ID, position, dates | (`member_id`, `_id`) |
| `training_types` | training types (soft deleted) | (`deleted_at`, `_id`) |
| `training_validations` | member ID, training ID, validator, dates, revocation | (`member_id`, `training_id`) unique, (`expires_at`, `_id`) |
| `role_history` | projection of authz assignments (ID = event ID) | (`member_id`, `at`) |
| `events` | event store (member, training type, validation aggregates) | from `eventstore` |
| `data_keys` | wrapped per-member and per-provisioning data keys | from `cryptox` |
| `outbox`, `locks` | outbox messages, relay and job leases | from `outbox` / `lease` |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8082` | Listen address |
| `PRINCIPAL_PUBLIC_KEY` | required | Verifies `X-Atl-Principal` |
| `AUTHZ_URL` | `http://localhost:8081` | authz ConnectRPC endpoint |
| `KAFKA_BROKERS` | `localhost:19092` | Outbox relay, `authz.assignment.v1` and `gateway.session.v1` consumers |
| `MONGO_URI` | `mongodb://localhost:27017/?directConnection=true` | MongoDB (replica set required) |
| `MONGO_DATABASE` | `members` | Database name |
| `CRYPTO_KEK_SOURCE` | `env` | `env` or `barbican` |
| `CRYPTO_KEK` | required with `env` | Base64 AES key encrypting the data keys |
| `OS_AUTH_URL`, `OS_APPLICATION_CREDENTIAL_ID`, `OS_APPLICATION_CREDENTIAL_SECRET` | required with `barbican` | OpenStack credentials |
| `OS_REGION_NAME` | empty | OpenStack region |
| `CRYPTO_KEK_BARBICAN_SECRET_ID` | required with `barbican` | Barbican secret holding the KEK |
| `GOOGLE_SA_JSON_FILE`, `GOOGLE_ADMIN_SUBJECT` | empty | Service account key file and admin to impersonate; both enable Workspace |
| `GOOGLE_DOMAIN` | `atelier-maker.fr` | Workspace domain of member addresses |
| `KEYCLOAK_URL`, `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET` | empty | Admin API client; all three enable Keycloak |
| `KEYCLOAK_REALM` | `atelier` | Realm |
| `KEYCLOAK_GOOGLE_IDP_ALIAS` | `google` | Google identity provider alias |
| `MEMBER_PURGE_DELAY` | `360h` (15 days) | Departure to erasure delay (not negative) |
| `MEMBER_PURGE_INTERVAL` | `1h` | Purge job interval |
| `MEMBERSHIP_RENEWAL_INTERVAL` | `6h` | Renewal job interval |
| `MEMBERSHIP_TERM_START_MONTH` | `9` | First month of the school year (1–12) |
| `MEMBER_DEFAULT_STATUS` | `active` | Status of new members |

Workspace and Keycloak must both be configured when `APP_ENV=production`.

Plus the common `APP_ENV`, `LOG_LEVEL`, `METRICS_ADDR`, `OTEL_EXPORTER_OTLP_ENDPOINT`
(see [environment variables](../quick-start.md#environment-variables)).
