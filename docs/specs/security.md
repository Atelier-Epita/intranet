# Security, permissions and privacy

## Authentication

- Keycloak handles the first-factor login, its sessions and login events. Keycloak only logs in through Google
  (Workspace accounts); it is an extra internal layer. Keycloak holds no second factor.
- Second factors are intranet-native: users register TOTP apps and WebAuthn security keys / passkeys in the
  intranet (`authz`, `/v1/authz/me/mfa`). TOTP secrets are encrypted with the user's data key (crypto-shredded
  at erasure). The first factor needs a session; adding more or deleting one needs a fresh step-up.
- Step-up authentication: only the writes flagged `Sensitive` in `pkg/catalog/permissions.go` require a second factor:
  bank connections, organisation and site settings, role create/update/delete/assign, member
  create/delete/force-delete, member PII export, Discord server authorization.
- One read requires it too: the identity data and ID photo of a borrower. No other read does.
- API keys and OAuth tokens never carry a step-up, and cannot enrol a second factor.
- The factor must be less than 15 minutes old. The gateway verifies the factor through authz
  (`/v1/auth/step-up/challenge` and `/verify`), then sets the session `acr` (`passkey`) and `auth_time` that
  services check. Five failed verifications in 5 minutes lock step-up for the user (persisted). TOTP codes
  cannot be replayed.
- The login is tied to the browser that started it (`atl_login` cookie).
- Login history is ingested from Keycloak events and stored.
- Local development: Keycloak is optional, a dev login (`admin` / `admin`) issues locally signed tokens.
  The gateway refuses to start if dev login is enabled with `APP_ENV=production`.

## Authorization (Permify)

Permify is the single source of authorization. Allow only, deny by default.

- **Permission catalogue**: every permission is declared in code (`<service>.<resource>.<action>`, e.g.
  `inventory.item.update`), flagged `global` or `project`, and `elevated` or not. The Permify schema is generated
  from the catalogue.
- **Roles are dynamic**: a role is a Permify entity; a grant gives a role a permission on a resource node.
  Users and API keys are assigned to roles.
- **Resource hierarchy** (inheritance): `organization → site → collection → resource`, plus `project → project resources`.
  A grant on a node applies to every descendant.
- **Global vs project**: project roles can only receive `project` permissions on their own project.
  Projects can never get global permissions (treasury, members, roles, ...).
- **Site of a project**: `authz` reads it from the creation of the project, never from the caller. A project only
  grants rights on resources of its own site. Moving a resource to another project needs the permission there too.
- **Files** follow their owner resource: the service that owns it decides, with its real project.
- **Keycloak role mapping**: a global role may be mapped to a Keycloak role; assignments are synced from Keycloak.
- **Admin mode**: grants of `elevated` permissions only apply when the request carries `admin_mode=true`
  (Permify contextual attribute). Admin menus use non-elevated permissions.
- **Approvals**: approval steps (purchases, expense claims, borrowing checkout, project spending) are permissions
  (e.g. `finance.purchase.approve`) restricted to resources (site, budget, project).

## Resource identifiers (ARN-like)

```
atl:<service>:<site|*>:<type>/<id>[/<sub-type>/<id>]
```

Examples: `atl:inventory:paris:item/01J...`, `atl:inventory:paris:item/*`, `atl:projects:*:project/01J.../*`.
Wildcards are only allowed as a trailing segment or for the site, so every pattern maps to a node of the hierarchy.

## API keys

- Owned by a user or a project; multiple keys per owner.
- Effective permissions = key scopes ∩ owner permissions (key scopes stored in Permify as grants to the key,
  both checks performed by `authz`).
- A key is not its owner: rights a user holds without a permission (own profile, inbox, documents they created or
  are invited to) are for signed-in users only (`Principal.SessionUserID`). A key needs the matching scope.
- Optional expiry, rotation, IP/CIDR allow-list (enforced at the gateway), last-used tracking.
- Stored hashed (only a prefix kept in clear), shown once at creation.
- Every call made with an API key is audited like a user action.
- When a member is deleted, their API keys, calendar link and personal webhooks are suspended until they are restored;
  erasure removes them.

## AI assistants (MCP)

- The `mcp` service exposes the intranet to MCP clients (Claude, ChatGPT) at its own host. It holds no
  identity: each call goes through the gateway with the caller's credential, so authz, audit and rate limits
  are those of the REST API.
- Credentials: OAuth 2.1 access tokens from Keycloak (authorization code + PKCE, dynamic client registration
  restricted to trusted redirect hosts, consent required) bound to the MCP resource by an audience mapper
  (scope `mcp`), or API keys. The MCP server checks issuer, audience and expiry; the gateway only accepts
  access tokens whose audience is in `OAUTH_AUDIENCES`.
- Bearer principals (API keys, access tokens) never carry a step-up: sensitive data stays browser-only and
  the MCP server refuses such operations upfront.
- Write operations are annotated destructive so that clients ask the user before acting.

## Audit

- immudb, written by the `audit` service from Kafka.
- Logged: all writes, sensitive reads (ID documents, bank data, payments, journal, exports), all API key calls, login
  events.
- Entries contain only identifiers (actor ID, resource ARN, action, timestamp, IP, request ID, outcome),
  never names, e-mails or free text containing PII.
- Audit logs are kept after account erasure.

## Personal data (GDPR)

- PII is encrypted at field level with a per-subject data key (DEK) wrapped by a KEK in OpenStack Barbican
  (local dev: static key from env). Crypto-shredding = deleting the DEK. Not applied to audit logs (no PII there).
- Account removal ≠ membership removal: membership history is kept (pseudonymised once the account is erased).
- Member departure: soft delete 15 days → hard delete: DEK destroyed, identifying data deleted, Workspace account
  disabled (Workspace deletion is manual). Data shared with others (borrowings, projects with other members, invoices)
  is kept and points to a pseudonymous "Ancien membre #xxxx".
- Legitimate interest exception: the identity (name, birth date) of a borrower with unreturned items is retained
  until the borrowing is resolved.
- ID documents: photo stored encrypted in a dedicated bucket, every access audited, deleted 1 day after complete
  return. Name and birth date are archived (retention configurable, default 5 years).
- User data export (right of access / portability) only contains data about the requester, never other people's
  data or confidential information.
- Retention delays are configurable per data type.
- Only strictly necessary cookies (session, language, theme) → no consent banner.

## Uploads

- Content type sniffing, size limits, server-side image conversion to webp, EXIF stripped, SVG sanitised.
- No antivirus scan.
- Short-lived presigned URLs; private buckets only.

## Edge protection

- Gateway rate limiting per IP and per user (Valkey), stricter on public endpoints.
- Public data cached (Valkey + HTTP cache headers).
- Security headers on the gateway and the web server (`frame-ancestors`, `nosniff`, referrer policy, HSTS over HTTPS).
- Outgoing calls to addresses given by users never follow redirects. Webhooks refuse private addresses; 3D printers may
  be on the local network, but never on loopback or link-local addresses.
