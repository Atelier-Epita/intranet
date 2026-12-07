---
title: authz
description: Authorization decisions, roles, grants, API keys, login history and organization settings, backed by MongoDB and Permify.
---

# authz

**Role**: the single authorization decision point. It answers `Check`, `CheckMany`, `LookupResources`,
`EffectivePermissions`, `SubjectRoles`, `LookupSubjects`, `AuthenticateAPIKey`, `StepUpChallenge` and `StepUpVerify` over
[internal RPC](../api/rpc-authz.md), and exposes a REST API for roles, grants, assignments, API keys, second factors,
login history and organization / site settings. MongoDB is the source
of truth; **Permify** evaluates relationship checks from tuples that authz derives from MongoDB. See the
[authorization model](../architecture/authorization.md).

**Limits**: it never sees resource data. Callers pass the target ARN and its parents (site, project) and authz
turns them into contextual tuples, so other services never write tuples. It does not authenticate users (the
gateway does, see [identity](../architecture/identity.md)); it only validates raw API keys for the gateway.

## Decisions

| Step | Behaviour |
|---|---|
| Unknown permission | `REASON_UNKNOWN_PERMISSION` (not in `pkg/catalog`) |
| Service principal | `kind=service` with an ID is always allowed (`Lookup` returns `all`, `EffectivePermissions` the whole catalogue) |
| Target resolution | ARN + parents → Permify entity, permission and contextual tuples; an unresolvable target is denied |
| Holders | user → the user; API key → the key, plus its owner when user-owned (both must be allowed: key grants ∩ owner permissions). Revoked, expired or unknown keys hold nothing |
| Default role | `DEFAULT_ROLE_FOR_USERS` (global role name) added as a contextual membership for every user holder; lookup cached 30 s |
| Gate | allowed but `Elevated` without admin mode → `REASON_ADMIN_MODE_REQUIRED`; `Sensitive` without step-up (`ACR == STEP_UP_ACR` and `auth_time` within `STEP_UP_MAX_AGE`) → `REASON_STEP_UP_REQUIRED` |

`LookupResources` and `EffectivePermissions` are computed from the **MongoDB grants** (role grants, default
role, key grants), not from Permify. For API keys the key scope is intersected with the owner scope.
`LookupResources` returns an empty scope when the gate would refuse the permission. `SubjectRoles` lists the
global and project roles of a user (assignments, Keycloak-synced roles, default role) or of an API key (its own
assignments only); events uses it for role invitations. `LookupSubjects` (service principals only) lists the users
whose roles grant a permission on a resource, from the same grants; notifications uses it to resolve recipients.

The REST handlers use the same authorizer in process (no RPC round trip).

## Second factors

Users register their second factors in the intranet (Keycloak only does the Google login):

- **TOTP** (`/v1/authz/me/mfa/totp`): SHA1, 6 digits, 30 s. The factor stays pending (invisible, deleted after
  15 minutes by a TTL index) until a first code confirms it. The secret is sealed with the user's data key
  (`cryptox` keyring, subject = user ID) and returned once with an `otpauth://` URI.
- **WebAuthn** security keys and passkeys (`/v1/authz/me/mfa/webauthn/begin` then `finish`, go-webauthn):
  resident key and user verification preferred, already registered keys excluded; the credential (public key,
  sign counter, flags) is stored as go-webauthn JSON. The user handle is the Keycloak ID; no name or e-mail is
  sent to the authenticator, which shows the factor name.
- The first factor only needs a user session; registering more and deleting one need a step-up less than
  `STEP_UP_MAX_AGE` old (`403 step_up_required`). At most 10 factors per user.
- Step-up verification (`StepUpChallenge` / `StepUpVerify`, gateway service principal only): codes are accepted
  within one time step and a used step is never accepted again; assertions consume a single-use ceremony (5 minutes)
  and are refused on sign counter regression. Five failures within 5 minutes lock verification for the user
  (`RESOURCE_EXHAUSTED`, persisted in `mfa_failures`); a success clears the failures.

## Permify synchronisation

```mermaid
flowchart LR
  cmd[Role / assignment / key command] -->|transaction: state + event + audit in outbox| mongo[(MongoDB)]
  cmd -->|incremental tuples| permify[(Permify)]
  rec[Reconciler] -->|every AUTHZ_RECONCILE_INTERVAL, at startup, after a failed write| permify
  mongo --> rec
```

- At startup: create the tenant (10 retries, 1 s apart), write the schema generated from the catalogue, seed,
  then reconcile.
- Incremental writes failing are logged and schedule a reconciliation (MongoDB already holds the change).
- Reconciliation reads every tuple of every schema entity type and applies the diff with the desired state
  (all non-deleted roles' grants, active assignments, active keys' grants). A mutex serialises it with writes.
- Checks pass the latest snap token and the schema version (depth 20).

## Background jobs

- **Seed** (idempotent, never overwrites): organization settings, sites `paris` and `strasbourg`, system roles
  `Bureau`, `Trésorier`, `Coordinateur`, `Lab Manager`, `Membre`, `Invité` (French data). `Bureau` maps to Keycloak
  role `intranet-admin`, `Trésorier` to `intranet-treasurer`. In development the dev admin user
  (`00000000-0000-4000-8000-000000000001`) is assigned `Bureau`.
- **Keycloak sync** (only when `KEYCLOAK_URL` is set), every `KEYCLOAK_SYNC_INTERVAL`: for each role with a
  `keycloak_role`, assigns missing members and removes stale `keycloak`-sourced assignments (manual ones are kept).
  When `KEYCLOAK_LOGIN_EVENTS` is on, imports `LOGIN` / `LOGIN_ERROR` admin events since a watermark (first run:
  last 24 h). The service account needs `view-users` and `view-events`.

## Dependencies

- Services: none called. Callers: gateway and every service through `authzclient` (see [internal RPC](../api/rpc-authz.md)).
- Infrastructure: MongoDB (replica set, transactions), Permify (gRPC), Kafka, Keycloak admin API (optional),
  Barbican (KEK, production).
- Libraries: `catalog`, `arn`, `principal`, `eventstore`, `outbox`, `audit`, `cloudevent`, `kafkax`, `mongox`,
  `httpx`, `problem`, `ids`, `config`, `logging`, `telemetry` (see [libraries](../libraries.md)).

## Inputs and outputs

| Kind | Name | Notes |
|---|---|---|
| HTTP | `GET /v1/public/settings` | anonymous; organization and sites, contact email as image path and spoken FR/EN labels |
| HTTP | `GET /v1/public/settings/contact-email.svg` | anonymous; configured contact address as SVG outlines, cached five minutes |
| HTTP | `/v1/authz/*` | permissions catalogue, `me/*`, roles, project roles, role directory, API keys, logins, assignments, settings: [API reference](/dev/api/authz) |
| RPC in | `authz.v1.AuthzService/*` | same port as REST, see [internal RPC](../api/rpc-authz.md) |
| Kafka out | `authz.role.v1` | `created`, `updated`, `grants_replaced`, `deleted` (ID, name, scope, project, Keycloak role, grants) |
| Kafka out | `authz.assignment.v1` | `created`, `removed` (ID, role, subject kind / ID, source); consumed by members (history) |
| Kafka out | `authz.apikey.v1` | `created`, `rotated`, `revoked` (ID, `key_id`, prefix, owner, grants, CIDRs, expiry; never the hash); consumed by the gateway |
| Kafka out | `audit.records.v1` | `authz.role.create/update/delete/assign/unassign`, `authz.apikey.create/rotate/revoke`, `authz.mfa.create/confirm/delete/erase`, `authz.mfa.verify` (success or denied; refs `user_id`, `kind` only), `settings.organization.update`, `settings.site.manage`, `settings.site.delete` |
| Kafka in | `gateway.session.v1` | `created`, `failed` → login history (source `gateway`, user agent ≤ 200 chars) |
| Kafka in | `members.member.v1` | `erased` → revoke the user's API keys, remove their assignments, delete their login history and second factors, shred their data key |

Events and audit records go through the transactional outbox (see [Kafka](../architecture/kafka.md) and
[CQRS](../architecture/cqrs.md)). The consumer group is `authz`; malformed events are logged and skipped.

### Permissions checked by the REST API

| Permission | Used for |
|---|---|
| `authz.role.read` / `create` / `update` / `delete` / `assign` | global roles, grants, assignments |
| `projects.project.manage_roles` | every `/projects/{id}/roles` route |
| `projects.apikey.manage` | `/projects/{id}/api-keys` |
| `authz.apikey.read`, `authz.apikey.revoke` (elevated) | all keys, admin revocation |
| `authz.login.read` (sensitive) | `/v1/authz/logins` |
| `settings.organization.update`, `settings.site.manage`, `settings.site.delete` | settings writes |

`/v1/authz/me/*` routes need an authenticated user principal only (plus a step-up for `/me/mfa` writes once a
factor exists, see [second factors](#second-factors)).

`GET /v1/authz/directory/roles?scope=global|project&project_id=` lists role cards (`id`, `name`, `scope`,
`project_id`; no grants, no assignments) for pickers such as event invitations. Global roles need an
authenticated user only (API keys and services need `authz.role.read`). Project roles are returned only when
the caller holds `projects.project.read` on the project or is assigned one of its roles; otherwise `403`.

## Data (MongoDB, database `authz`)

| Collection | Key fields | Indexes |
|---|---|---|
| `roles` | `name`, `description`, `scope` (`global`/`project`), `project_id`, `keycloak_role`, `system`, `grants[]` (permission, resource pattern), `version`, `deleted_at` (soft delete) | (`name`, `project_id`), (`scope`, `project_id`, `_id`), `keycloak_role` |
| `assignments` | `role_id`, `subject_kind` (`user`/`api_key`), `subject_id`, `source` (`manual`/`keycloak`), `active`, `removed_at` | unique (`role_id`, `subject_kind`, `subject_id`) where `active`; (`subject_kind`, `subject_id`, `active`); (`role_id`, `active`, `_id`) |
| `api_keys` | `prefix`, `hash` (HMAC-SHA256 with the pepper), `owner_kind`, `owner_id`, `name`, `grants[]`, `allowed_cidrs`, `expires_at`, `last_used_at` (updated at most once a minute), `revoked_at` | unique `prefix`; (`owner_kind`, `owner_id`, `_id`) |
| `logins` | `event_id`, `user_id`, `time`, `ip`, `user_agent`, `outcome`, `reason`, `source` (`gateway`/`keycloak`) | unique `event_id`; (`user_id`, `_id`) |
| `mfa_factors` | `user_id`, `kind` (`totp`/`webauthn`), `name`, `created_at`, `last_used_at`, `pending`, `pending_until`, `secret` (sealed), `last_step`, `credential_id`, `credential` (go-webauthn JSON) | (`user_id`, `pending`, `_id`); unique `credential_id`; TTL `pending_until` |
| `mfa_ceremonies` | single-use WebAuthn sessions: `user_id`, `purpose` (`register`/`step_up`), `name`, `session`, `expires_at` | TTL `expires_at` |
| `mfa_failures` | `user_id`, `at` | (`user_id`, `at`); TTL 5 minutes on `at` |
| `data_keys` | wrapped per-user keys of the TOTP secrets (`cryptox`) | |
| `settings` | `organization` document, `watermark:keycloak_events` | |
| `sites` | `_id`, `name`, `address` | |
| `events` | event store (roles, assignments, keys) | unique (`aggregate_id`, `version`); (`type`, `_id`) |
| `outbox` | pending Kafka messages | |

API keys have the form `atl_<prefix>_<secret>` (8-character prefix, 32 random bytes in base32); only the hash
and the prefix are stored, the raw key is returned once at creation or rotation.

Owner kinds: `user`, `project` and `device`. Device keys are issued, rotated and revoked only by the `devices`
service principal through `/internal/v1/devices/{id}/api-keys` (never routed by the gateway) and cannot hold grants:
they authenticate device agents, which the [devices](./devices.md) service authorizes by key owner.

### Permify schema

Generated from the catalogue at startup (`internal/schema`):

| Entity | Relations / permissions |
|---|---|
| `user`, `api_key` | none |
| `role`, `project_role` | `member @user @api_key` |
| `organization` (ID `main`) | per permission: `<relation>_grant`, permission = grant |
| `site` | `organization`; permission = grant or `organization.<relation>` |
| `project` | `organization`, `site`; project-defined permissions = grant or site or organization |
| `<service>_<type>` | `organization`, `site`, `project` (project resource types); per action: `<action>_grant`, permission = grant or site or organization (or project for project permissions) |

Grant subjects are `role#member` and `api_key`, plus `project_role#member` for project-scoped permissions. The
catalogue types `settings_organization`, `settings_site` and `projects_project` map to the structural
`organization`, `site` and `project` entities.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8081` | Listen address (REST and ConnectRPC) |
| `PRINCIPAL_PUBLIC_KEY` | required | Base64 Ed25519 key verifying principal tokens |
| `MONGO_URI`, `MONGO_DATABASE` | `mongodb://localhost:27017/?directConnection=true`, `authz` | Source of truth |
| `KAFKA_BROKERS` | `localhost:19092` | Events, audit records, consumed topics |
| `PERMIFY_ADDR` | `localhost:3478` | Permify gRPC endpoint |
| `PERMIFY_TENANT` | `t1` | Permify tenant (created if missing) |
| `PERMIFY_API_KEY` | empty | Bearer token sent to Permify |
| `AUTHZ_APIKEY_PEPPER` | dev pepper outside production | HMAC pepper for API key hashes; required in production |
| `DEFAULT_ROLE_FOR_USERS` | empty | Name of a global role implicitly held by every user |
| `STEP_UP_ACR`, `STEP_UP_MAX_AGE` | `passkey`, `15m` | Step-up requirement for sensitive permissions and second factor management |
| `WEBAUTHN_RP_ID` | `localhost`; required in production | WebAuthn relying party ID (the web host name) |
| `WEBAUTHN_RP_NAME` | `L'Atelier` | Relying party name, also the TOTP issuer |
| `WEBAUTHN_ORIGINS` | `http://localhost:3000`; required in production | Comma-separated origins allowed in WebAuthn responses |
| `CRYPTO_KEK_SOURCE`, `CRYPTO_KEK` | `env`, required | KEK of the per-user keys sealing TOTP secrets (or Barbican, see [libraries](../libraries.md)) |
| `AUTHZ_RECONCILE_INTERVAL` | `5m` | Full Permify reconciliation period |
| `KEYCLOAK_URL` | empty | Enables the Keycloak sync |
| `KEYCLOAK_REALM` | `atelier` | Realm |
| `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET` | empty | Service account; required with `KEYCLOAK_URL` |
| `KEYCLOAK_ROLE_CLIENT` | empty | `clientId` owning the mapped roles (e.g. `intranet`); empty means realm roles. The service account then also needs `view-clients` |
| `KEYCLOAK_SYNC_INTERVAL` | `5m` | Role sync and login import period |
| `KEYCLOAK_LOGIN_EVENTS` | `true` | Import Keycloak login events |

Intervals must be positive. Plus the common `APP_ENV`, `LOG_LEVEL`, `METRICS_ADDR`, `OTEL_EXPORTER_OTLP_ENDPOINT`
(see [environment variables](../quick-start.md#environment-variables)).
