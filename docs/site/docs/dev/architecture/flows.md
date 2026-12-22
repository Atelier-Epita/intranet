---
title: Main flows
description: Sequence diagrams of the login, a request, member provisioning, member erasure and borrowing.
---

# Main flows

## Login

```mermaid
sequenceDiagram
  actor U as Browser
  participant G as gateway
  participant V as Valkey
  participant K as Keycloak
  U->>G: GET /v1/auth/login?redirect=/app
  G->>V: store the flow (state, nonce, PKCE, browser), 10 min
  G-->>U: redirect to Keycloak, cookie atl_login
  U->>K: Google login
  K-->>U: redirect to /v1/auth/callback
  U->>G: code, state, cookie atl_login
  G->>V: consume the flow, compare the browser
  G->>K: exchange the code, verify the ID token
  G->>V: create the session
  G-->>U: redirect to the web app, cookie atl_session
```

A failure redirects to `/login?error=login_failed`. Both results are published on `gateway.session.v1`.

## Request and permission check

```mermaid
sequenceDiagram
  actor C as Client
  participant G as gateway
  participant S as service
  participant A as authz
  C->>G: PATCH /v1/members/{id}
  G->>G: origin, body limit, identity, rate limit
  G->>S: request with X-Atl-Principal
  S->>A: Check(token, permission, ARN, parents)
  A-->>S: allowed, or a reason
  S-->>C: answer, or 403 problem
```

## Member provisioning

```mermaid
sequenceDiagram
  participant Ad as Administrator
  participant M as members
  participant GW as Google Workspace
  participant KC as Keycloak
  Ad->>M: POST /v1/members
  M->>M: store a sealed provisioning
  M->>GW: create first.last@domain
  M->>KC: create the user, link the Google identity
  M->>M: create the member and the current term, shred the provisioning
  M-->>Ad: 201, initial password shown once
  Note over M: a failed step answers 202 and can be retried
```

## Member erasure

```mermaid
sequenceDiagram
  participant M as members
  participant P as Workspace and Keycloak
  participant K as Kafka
  participant O as other services
  M->>P: departure: suspend both accounts
  M->>K: members.member.deleted
  K->>O: API keys, calendar link and personal webhooks suspended
  Note over M: restore possible for 15 days
  M->>P: erasure: delete the Keycloak user
  M->>M: destroy the data key, keep a pseudonymous stub
  M->>K: members.member.erased
  K->>O: each service removes what it holds
```

| Service | On `members.member.erased` |
|---|---|
| authz | Revokes API keys, removes assignments, logins and second factors |
| files | Deletes the files of the member |
| events | Revokes the calendar token, removes the member from invitations |
| borrowing | Cancels drafts, shreds the names (once every item is back) |
| projects | Removes the member; marks an erased owner |
| notifications | Deletes inbox, preferences and webhooks |
| search | Deletes the document and the ID in access lists |
| devices | Removes the member from prints |
| discord | Removes the managed roles and the link (already on `deleted`) |

Terms, mandates and audit records stay: they hold identifiers only. The Workspace account stays suspended.

## Borrowing

```mermaid
sequenceDiagram
  actor U as Member
  participant B as borrowing
  participant I as inventory
  participant S as signatures
  U->>B: create the sheet, add photos
  B->>I: read the items, resolve scanned codes
  U->>B: submit
  B->>S: PDF to sign (awaiting_signature)
  S-->>B: signed (pending_approval)
  U->>B: approve
  B->>B: check the items again under a lease (checked_out)
  B-->>I: event checked_out: items become borrowed
  U->>B: return, all or part (partially_returned, returned)
  B-->>I: event items_returned: items become available
```

Codes are read in photos by [vision](../services/vision.md). Reminders go through
[notifications](../services/notifications.md).
