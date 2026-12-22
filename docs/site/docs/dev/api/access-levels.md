---
title: Access levels
description: Public, authenticated, permission-gated, admin-mode (elevated) and passkey (sensitive) endpoints.
---

# Access levels

Each endpoint falls into one of the levels below. Authentication is done by the gateway; every permission
decision is taken by authz (deny by default) — see [authorization](../architecture/authorization.md).

| Level | Who | How it is enforced | Marker in the reference |
|---|---|---|---|
| **Public** | anyone, no credentials | `security: []` in the OpenAPI file; still rate limited per IP | no lock |
| **Authenticated** | any signed-in user or API key | the service (`pkg/principal` middleware or `authzclient`) refuses anonymous calls with `401 unauthenticated`; self-service endpoints (`/me`) need no permission | `session` / `apiKey` |
| **Permission** | callers holding a permission on the resource (or a parent: site, project) | authz `Check` → `403 forbidden` | permission named in the summary |
| **Elevated** (admin) | callers holding an *elevated* permission **and** in admin mode | header `X-Atl-Admin-Mode: 1` → principal claim `adm`; otherwise `403 admin_mode_required` | "elevated" in the summary |
| **Sensitive** | callers holding a *sensitive* permission **and** a second factor step-up (TOTP or WebAuthn key registered in the intranet) less than 15 minutes old | principal ACR `passkey` + auth time; otherwise `403 step_up_required` (the web app then calls `POST /v1/auth/step-up/challenge` and `/verify`). API keys never get sensitive permissions | "sensitive" in the summary |

Elevated and sensitive flags are declared in the permission catalogue (`pkg/catalog/permissions.go`).

## Public endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/v1/auth/config` | Available login methods |
| GET | `/v1/auth/login`, `/v1/auth/callback` | OIDC Authorization Code + PKCE flow |
| POST | `/v1/auth/dev-login` | Dev login (`APP_ENV=development` and `AUTH_DEV_LOGIN=true` only) |
| GET | `/v1/public/settings` | Organization name, sites and public settings (cached by the gateway) |

## Authenticated, no permission (self-service)

`GET /v1/auth/me`, `POST /v1/auth/logout`, `POST /v1/auth/step-up/challenge`, `POST /v1/auth/step-up/verify`,
`GET /v1/auth/step-up` (dev login only), `GET /v1/authz/me/permissions`, `GET /v1/authz/me/assignments`,
`GET /v1/authz/me/logins`, `/v1/authz/me/api-keys` (users only), `/v1/authz/me/mfa` (users only; once a factor
exists, adding or deleting one needs a step-up),
`GET /v1/members/me`, `GET /v1/members/me/export` (GDPR export of the caller's own data),
`PUT /v1/members/me/onboarding` (only while the onboarding form is requested). Members can also
read and partly update their own profile (`GET`/`PATCH /v1/members/{id}` on themselves). API keys only get their
owner's public profile from `GET /v1/members/me`; they need
the matching scopes to read or update them otherwise, and cannot use the export or the onboarding form.

## Elevated permissions (admin mode)

| Permission | Endpoints |
|---|---|
| `authz.apikey.read` | `GET /v1/authz/api-keys` |
| `authz.apikey.revoke` | `DELETE /v1/authz/api-keys/{key}` |
| `inventory.item.read_all` | `GET /v1/inventory/items?include_deleted=true` (soft-deleted items) |
| `events.event.manage_all` | read, update and delete any event, private ones included (`/v1/events/*`) |
| `borrowing.sheet.read_all` | borrowing (in progress) |
| `projects.project.read_all` | projects (not started) |

## Sensitive permissions (second factor step-up)

| Permission | Endpoints |
|---|---|
| `audit.record.read` | `GET /v1/audit/records`, `GET /v1/audit/records/{id}` |
| `authz.login.read` | `GET /v1/authz/logins` |
| `members.member.read_private` | `GET /v1/members/{id}?private=true` (someone else's private fields; audited) |
| `members.member.export` | `GET /v1/members/export.csv` (audited) |
| `members.member.force_delete` | `DELETE /v1/members/{id}?force=true` (immediate erasure) |
| `borrowing.identity.read` | borrowing (in progress): reading ID documents of external persons |
| `finance.*` (issue, approve, budget, accounts, export) | finance (not started) |

## Resource-scoped endpoints

- **files**: reading needs `<service>.<type>.read` on the owner resource ARN, uploading and deleting
  `<service>.<type>.update` (project resources: `projects.file.read` / `projects.file.write`); permissions
  missing from the catalogue are denied.
- **project roles and keys** (`/v1/authz/projects/{id}/…`): `projects.project.manage_roles` or
  `projects.apikey.manage` on that project.
- **members list**: filtered by the caller's read scope (global, per site).
