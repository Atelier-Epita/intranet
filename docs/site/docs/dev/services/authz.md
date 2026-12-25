---
title: authz
description: Authorization decisions, roles, API keys, second factors, login history and settings.
---

# authz

Takes every authorization decision, over [RPC](../api/rpc-authz.md), and manages roles, API keys, second factors,
login history and the organization and site settings. MongoDB is the source of truth; Permify evaluates the
relationships. The rules are in the [authorization model](../architecture/authorization.md).

It never sees the data of the other services: callers send the ARN of the resource and its parents.

OpenAPI: [authz](/dev/api/authz).

## Permissions

| Action | Permission |
|---|---|
| Global roles, grants, assignments | `authz.role.read`, `create`, `update`, `delete`, `assign` |
| Roles of a project | `projects.project.manage_roles` on the project |
| API keys of a project | `projects.apikey.manage` on the project |
| Every API key: list, revoke | `authz.apikey.read`, `authz.apikey.revoke` (elevated) |
| Login history of everyone | `authz.login.read` |
| Organization settings | `settings.organization.update` |
| Create, change, delete a site | `settings.site.manage` |
| Own assignments, logins, keys, factors (`/v1/authz/me/*`) | Signed-in user |
| Role names for pickers (`/v1/authz/directory/roles`) | Signed-in user for global roles; `projects.project.read` or a role of the project for project roles |

A role is only managed by those who hold everything it gives: see
[giving rights](../architecture/authorization.md#giving-rights).

## Projects

The projects service creates the default roles of a new project, and authz reads the site of the project from that
event. It is the only site it believes: the `site` or parent sent by a caller is ignored when it differs, and a
project gives rights only on resources of its own site.

- **Unknown site**: when the default roles of a project were not created by `projects`, its members keep the project
  and its own resources but lose their rights on its items, documents and events. authz logs
  `project roles without a trusted site` once per project. A role created by the `projects` service repairs it.

## API keys

- Format `atl_<prefix>_<secret>`. Only the prefix and an HMAC of the key are stored; the key is shown once.
- A key of a user has what its grants **and** its owner allow. A key of a project only holds project permissions. A
  key of a device holds none: it is issued by [devices](./devices.md) through an internal route and only opens the
  agent API.
- When a member is deleted, their keys are suspended (`authz.apikey.suspend`) and work again if the member is
  restored (`authz.apikey.resume`). The events `suspended` and `resumed` of each key make the gateway drop it from its
  cache. Erasure revokes them.

## Second factors

| Factor | Details |
|---|---|
| TOTP | 6 digits, 30 s. Confirmed by a first code within 15 minutes; the secret is sealed with the key of the user |
| WebAuthn | Security keys and passkeys. No name or e-mail is sent to the authenticator |

- The first factor needs a browser session; bearer tokens are refused. Adding or deleting another one needs a
  step-up. A user has 10 factors at most.
- A code is accepted once, an assertion consumes a challenge of 5 minutes, and 5 failures in 5 minutes lock the
  verification.

## Settings

`GET /v1/public/settings` never gives the contact address as text: `contact_email` is empty, `contact_email_image`
points to `/v1/public/settings/contact-email.svg` (the address drawn as outlines, cached 5 minutes) and
`contact_email_alt` holds the spoken form in French and English. The authenticated settings hold the plain address.

## Jobs

| Job | Period | Work |
|---|---|---|
| Renamed permissions | start-up | Changes `sales.item.*` into `projects.item.*` in the stored roles and API keys. Audited |
| Seed | start-up | Creates what is missing: settings, sites `paris` and `strasbourg`, the default roles. Never overwrites |
| Reconcile | `AUTHZ_RECONCILE_INTERVAL`, and after a failed write | Aligns Permify with MongoDB |
| Keycloak sync | `KEYCLOAK_SYNC_INTERVAL` | Assigns the roles mapped to a Keycloak role, each on its own; imports login events |

The seed does not change existing roles: a permission added by a release, such as `projects.preset.manage`, has to be
given to them by hand, by a super administrator.

**First super administrator**: create the role `intranet-superadmin` in Keycloak and give it to one or two people; the
next sync assigns the role. While it is missing from Keycloak, each sync logs an error for it and goes on with the other
roles.

| Seeded role | Main rights | Keycloak role |
|---|---|---|
| Super-administrateur | `*`: everything, later permissions included. The only one able to manage every role | `intranet-superadmin` |
| Bureau | Everything except bank connections, accounting exports and closing a fiscal year | `intranet-admin` |
| Trésorier | Finance, sales and production, reads members, projects and the inventory with its costs, reserves stock | `intranet-treasurer` |
| Coordinateur | Events and projects; reads members, inventory, borrowing, sales and production; broadcasts | – |
| Lab Manager | Inventory, devices, borrowing except identity data, trainings, production | – |
| Membre | Creates events, projects, sheets, expense claims and purchase requests; prints | – |
| Invité | Reads events and inventory | – |

## Events and audit

| Topic | Content |
|---|---|
| out `authz.role.v1`, `authz.assignment.v1`, `authz.apikey.v1` | Role, assignment and key changes; never a hash |
| out `audit.records.v1` | `authz.role.*`, `authz.apikey.*`, `authz.mfa.*`, `settings.*` |
| in `gateway.session.v1` | Login history |
| in `members.member.v1` | `deleted`, `restored`, `erased`: suspends, resumes or removes the access of the member |

## Data

Database `authz`.

| Collection | Content |
|---|---|
| `roles`, `assignments` | Roles with their grants; who holds them |
| `api_keys` | Keys: prefix, hash, owner, grants, networks, expiry |
| `logins` | Login history, deleted after `LOGIN_HISTORY_RETENTION` |
| `mfa_factors`, `mfa_ceremonies`, `mfa_failures` | Second factors, pending challenges, failures |
| `settings`, `sites` | Organization, sites, import position, suspended key owners |
| `events`, `outbox`, `data_keys` | Event log, messages, sealed keys |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PERMIFY_ADDR`, `PERMIFY_TENANT`, `PERMIFY_API_KEY` | `localhost:3478`, `t1`, empty | Permify |
| `PERMIFY_TLS`, `PERMIFY_CA_FILE` | `false`, empty | TLS of Permify |
| `LOGIN_HISTORY_RETENTION` | `8760h` | How long the login history is kept |
| `AUTHZ_APIKEY_PEPPER` | development value | Key of the API key hashes; required in production |
| `DEFAULT_ROLE_FOR_USERS` | empty (`Membre` in compose) | Role held by every user |
| `STEP_UP_ACR`, `STEP_UP_MAX_AGE` | `passkey`, `15m` | Step-up rule |
| `WEBAUTHN_RP_ID` | `localhost` | Host name of the web app; required in production |
| `WEBAUTHN_RP_NAME` | `L'Atelier` | Name shown by the authenticator |
| `WEBAUTHN_ORIGINS` | `http://localhost:3000` | Allowed origins; required in production |
| `AUTHZ_RECONCILE_INTERVAL` | `5m` | Permify reconciliation |
| `KEYCLOAK_URL` | empty | Enables the Keycloak sync |
| `KEYCLOAK_REALM` | `atelier` | Realm |
| `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET` | empty | Service account with `view-users` and `view-events` |
| `KEYCLOAK_ROLE_CLIENT` | empty | Client owning the mapped roles (also needs `view-clients`); empty for realm roles |
| `KEYCLOAK_SYNC_INTERVAL` | `5m` | Sync period |
| `KEYCLOAK_LOGIN_EVENTS` | `true` | Imports login events |

It also needs the KEK variables.
