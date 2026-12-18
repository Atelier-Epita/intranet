---
title: Main flows
description: Sequence diagrams of the login (BFF), permission check, member provisioning and erasure flows.
---

# Main flows

## Login (BFF, OIDC Authorization Code + PKCE)

```mermaid
sequenceDiagram
  autonumber
  actor U as Browser
  participant W as web
  participant G as gateway
  participant V as Valkey
  participant K as Keycloak (Google IdP)
  participant Ka as Kafka
  U->>W: /login → "Se connecter avec Google"
  U->>G: GET /v1/auth/login?redirect=/app
  G->>V: store flow (state, nonce, PKCE verifier), TTL 10 min
  G-->>U: 302 to Keycloak authorize URL
  U->>K: authenticate (Google only)
  K-->>U: 302 /v1/auth/callback?code&state
  U->>G: GET /v1/auth/callback
  G->>V: consume flow (single use)
  G->>K: exchange code + verifier, verify ID token and nonce
  G->>V: create session (tokens stay server side), drop previous session
  G->>Ka: gateway.session.created + audit record (async)
  G-->>U: 302 WEB_URL/app, Set-Cookie atl_session (HttpOnly, SameSite=Lax)
  U->>G: GET /v1/auth/me
  G->>G: sign principal token
  G-->>U: profile + effective permissions + can_admin_mode
```

Failures redirect to `/login?error=login_failed` and emit `gateway.session.failed`. In development the
web app may call `POST /v1/auth/dev-login` instead (no IdP).

## Authenticated request and permission check

```mermaid
sequenceDiagram
  autonumber
  actor C as Client
  participant G as gateway
  participant S as service (e.g. members)
  participant A as authz
  participant P as Permify
  C->>G: PATCH /v1/members/{id} (cookie or API key, X-Atl-Admin-Mode)
  G->>G: strip X-Atl-* headers, CORS/CSRF, body limit, rate limit
  alt API key
    G->>A: AuthenticateAPIKey (cached 1 min in Valkey)
    G->>G: check expiry and allowed CIDRs
  else session cookie
    G->>G: load session, refresh OIDC tokens if close to expiry
  end
  G->>S: proxy with X-Atl-Principal (Ed25519 JWT, 2 min)
  S->>S: verify principal token
  S->>A: Check(principal_token, members.member.update, ARN, parents)
  A->>P: check(user or key+owner, contextual tuples for parents)
  P-->>A: allowed?
  A->>A: admin mode / step-up gates
  A-->>S: ALLOWED or DENIED / ADMIN_MODE_REQUIRED / STEP_UP_REQUIRED
  S-->>G: 200 or 403 problem+json
  G-->>C: response (+ audit record when an API key was used)
```

## Member provisioning

```mermaid
sequenceDiagram
  autonumber
  participant Ad as Admin
  participant M as members
  participant A as authz
  participant GW as Google Workspace
  participant KC as Keycloak admin API
  participant DB as MongoDB members
  Ad->>M: POST /v1/members {first_name, last_name, ...}
  M->>A: Check members.member.create (site parents)
  M->>DB: provisioning record (PII + initial password sealed)
  M->>GW: create prenom.nom[N]@domain (first free address)
  M->>KC: create user → Keycloak ID = member ID
  M->>KC: link Google identity provider
  M->>DB: transaction: members.member.created event + member state + outbox (event, audit)
  M->>DB: open membership term (school year)
  M->>DB: delete provisioning record, shred its key
  M-->>Ad: 201 {member, workspace_initial_password (shown once)}
  Note over M,DB: any provider failure → 202 {provisioning: provisioning_failed};<br/>POST /provisionings/{id}/retry resumes at the failed step
```

## Member erasure

```mermaid
sequenceDiagram
  autonumber
  participant Ad as Admin or purge job
  participant M as members
  participant GW as Google Workspace
  participant KC as Keycloak
  participant DB as MongoDB members
  participant K as Kafka
  participant A as authz
  Ad->>M: DELETE /v1/members/{id} (departure)
  M->>GW: suspend account
  M->>KC: disable user
  M->>DB: members.member.deleted (purge_at = now + 15 days)
  Note over M: restore possible until purge_at
  Ad->>M: purge job (hourly, leased) or DELETE ?force=true (sensitive)
  M->>GW: suspend (if not already)
  M->>KC: delete user
  M->>DB: Keyring.Shred(member ID): DEK destroyed
  M->>DB: replace state with stub "Ancien membre #xxxxxxxx" + members.member.erased
  DB-->>K: outbox relay publishes members.member.erased
  K->>A: consume erased
  A->>A: revoke user API keys, remove role assignments, delete login history
```

Membership terms, mandates and audit records are kept (they contain identifiers only). The Workspace account
stays suspended; deleting it is a manual operation.

## Borrowing

The borrowing service is implemented in `services/borrowing` but not deployed yet (no compose entry, no gateway
route, no web screen). The diagram follows the code; the custody consumer is in inventory.

```mermaid
sequenceDiagram
  autonumber
  actor U as Member (web)
  participant B as borrowing
  participant I as inventory
  participant F as files
  participant V as vision
  participant S as signatures
  participant DB as MongoDB borrowing
  participant K as Kafka
  U->>B: POST /v1/borrowing/sheets (borrower, site, item_ids, due_at)
  B->>I: GET /v1/inventory/items/:id (forwarded principal)
  B->>DB: sheet draft + borrowing.sheet.created + outbox
  U->>F: upload checkout photos (owner atl:borrowing:site:sheet/id)
  U->>B: POST /sheets/:id/detect-items (file_ids)
  B->>F: download photos
  B->>V: POST /v1/detect/qr (service principal)
  B->>I: GET /v1/inventory/resolve/:code
  B-->>U: suggested items (editable)
  U->>B: PATCH /sheets/:id (items, checkout_photo_ids)
  U->>B: POST /sheets/:id/submit
  B->>S: POST /internal/v1/envelopes (sheet PDF, borrower, fields)
  B->>DB: awaiting_signature + borrowing.sheet.signature_requested
  U->>S: borrower signs in Documenso (embedded, or phone through the QR code)
  S->>F: signed PDF + certificate (owner the sheet)
  S-->>K: signatures.envelope.v1 completed
  K->>B: signing consumer: pending_approval + borrowing.sheet.submitted
  U->>B: POST /sheets/:id/approve (approver or member borrower)
  B->>I: re-check items (available, same site)
  B->>DB: checked_out + approved + checked_out + outbox
  DB-->>K: relay publishes borrowing.sheet.v1 checked_out
  K->>I: custody consumer: items → emprunté (sheet ID kept)
  U->>B: POST /sheets/:id/returns (item_ids, photo_ids, condition_note)
  B->>DB: partially_returned or returned + items_returned (+ returned)
  DB-->>K: relay publishes borrowing.sheet.v1 items_returned
  K->>I: custody consumer: items back to available
  Note over B,DB: external borrower: once no sheet is unresolved, leased jobs<br/>delete ID photo and contact (24h), then crypto-shred the identity (5 years)
```

Reminders (`borrowing.reminder.v1`) are produced by a leased job but have no consumer yet. External persons are
created beforehand through `POST /v1/borrowing/persons`, optionally pre-filled by `POST /v1/borrowing/identity/extract`
(vision `/v1/extract/identity`, nothing stored); a sheet of an external borrower can only be submitted once an ID
photo is stored.
