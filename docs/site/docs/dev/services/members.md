---
title: members
description: Profiles, account creation, onboarding, documents to sign, departure, terms, mandates and trainings.
---

# members

Owns the member profiles. It creates the Google Workspace and Keycloak accounts, handles departures and erasure, and
keeps statuses, yearly terms, board mandates and trainings. The Keycloak ID is the member ID.

It never deletes a Workspace account, only suspends it. Trainings are indicative: nothing locks a machine.

OpenAPI: [members](/dev/api/members). CSV: [members](../csv-formats.md#members).

## Permissions

| Action | Permission |
|---|---|
| List, read a profile, terms, mandates, trainings, history | `members.member.read`; own profile for a signed-in user |
| Private fields of someone else (`?private=true`) | `members.member.read_private`, audited |
| Create, import, retry a creation, synchronise from Keycloak | `members.member.create` (sensitive) |
| Update, ask for the onboarding form, set a status, terms and mandates | `members.member.update` |
| Delete, restore, list deleted members | `members.member.delete` (sensitive) |
| Erase at once (`?force=true`) | `members.member.force_delete` (sensitive) |
| CSV export | `members.member.export` (sensitive) |
| Statuses | `members.status.manage` |
| Training types | `members.training.manage` |
| Validate, revoke a training; expiring trainings | `members.training.validate` |
| Documents to sign, their versions and signatories | `members.document.manage` |
| List and sign one's own documents | Signed-in user, never an API key |
| Names and photos for pickers (`/v1/members/directory`) | Signed-in user; `members.member.read` for a key |

## Provisioning

`POST /v1/members` and each line of an import:

1. pick a free address `first.last@GOOGLE_DOMAIN`, then `first.last2`, and so on (409
   `workspace_email_unavailable` after 20);
2. create the Workspace user with a random password, to change at first login;
3. create the Keycloak user and link the Google identity;
4. create the member and open the current term.

The answer is 201 with `workspace_initial_password`, shown once. If a step fails it is 202 with the provisioning
(`workspace_failed`, `keycloak_failed`, `keycloak_link_failed`, `store_failed`);
`POST /v1/members/provisionings/{id}/retry` continues from there. Without Google or Keycloak settings, fakes are used
in development.

A profile is also created at the first login of an unknown user, or with `POST /v1/members/sync/{id}`.

## Onboarding

A new member has `onboarding_required`: the web app shows the onboarding form instead of its pages.
`PUT /v1/members/me/onboarding` saves the name, personal e-mail, phone and photo, and clears the flag. With
`draft: true` it saves without clearing, while the Discord account is being linked.
`POST /v1/members/{id}/onboarding` asks for the form again.

## Documents to sign

Charter, rules and other documents, signed in Documenso through [signatures](./signatures.md).
Decision: `docs/specs/decisions/2026-12-23-signed-documents.md`.

1. A manager creates a document (`title`, `blocking`), uploads a PDF to [files](./files.md) with the owner
   `atl:members:*:document/<id>`, then publishes it with `POST /v1/members/documents/{id}/versions`.
2. The member asks for the signature: a page with their name, the version and the date is added to the PDF.
3. The signed copy and its certificate belong to `atl:members:*:member/<id>/signature/<id>`.

| State for a member | Meaning |
|---|---|
| `required` | Never signed |
| `outdated` | Signed before the last version published with `requires_signature` |
| `signed` | Signed that version or a later one |

- A version never changes; its SHA-256 is checked before signing and printed on the signature page.
- The web app shows the blocking documents before its pages, after the onboarding form. The API does not enforce it.
- An archived document is no longer signed; its signatures are kept. Without `PRINCIPAL_SIGNING_KEY`, nobody can sign.

## Privacy

- Personal e-mail, phone and birth date are sealed. Only the member and `read_private` holders read them; a write on
  someone else never returns them.
- A member changes their own profile, except the name, poles and sites.
- An API key only gets the public profile of its owner, unless its scopes give more.
- The photo is a file owned by `atl:members:*:member/<id>`. Any signed-in user can read files of this owner: never
  attach anything confidential to it.
- `GET /v1/members/me/export` gives a person their own data, audited.

## Life of a member

| Object | Rule |
|---|---|
| Status | Configurable; `auto_renew` renews the term every year |
| Term | School year, opened at creation or by the renewal job, never removed |
| Mandate | Position with a start and an optional end |
| Training | A type with a validity in days (0: no expiry) and one validation per member; validating again renews it |
| Departure | Accounts suspended, member hidden, restorable for `MEMBER_PURGE_DELAY` |
| Erasure | Keycloak user deleted, data key destroyed, pseudonym kept. See [the flow](../architecture/flows.md#member-erasure) |

The history of a member merges their events, terms, mandates, trainings and role assignments.

## Jobs

| Job | Period | Work |
|---|---|---|
| `members-purge` | `MEMBER_PURGE_INTERVAL` | Erases the members whose delay is over |
| `members-renewal` | `MEMBERSHIP_RENEWAL_INTERVAL` | Opens the terms of the current year |

## Events and audit

| Topic | Content |
|---|---|
| out `members.member.v1`, `members.training.v1` | Profile events with sealed personal data; trainings with IDs only |
| out `members.document.v1` | Documents, versions and signatures, with IDs only for people |
| out `audit.records.v1` | `members.member.*`, `provisioning.*`, `status.*`, `term.create`, `mandate.*`, `training.*` |
| in `authz.assignment.v1` | Role history |
| in `gateway.session.v1` | Profile at first login |
| in `signatures.envelope.v1` | Result of the signatures |

## Data

Database `members`: `members`, `provisionings`, `statuses`, `membership_terms`, `mandates`, `training_types`,
`training_validations`, `documents`, `document_versions`, `document_signatures`, `role_history`, `events`, `data_keys`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `GOOGLE_SA_JSON_FILE`, `GOOGLE_ADMIN_SUBJECT` | empty | Service account and administrator to act as; required in production |
| `GOOGLE_DOMAIN` | `atelier-maker.fr` | Domain of the addresses |
| `KEYCLOAK_URL`, `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET` | empty | Admin API; required in production |
| `KEYCLOAK_REALM`, `KEYCLOAK_GOOGLE_IDP_ALIAS` | `atelier`, `google` | Realm and identity provider |
| `PRINCIPAL_SIGNING_KEY` | empty | Calls to files and signatures; documents cannot be signed without it |
| `FILES_URL`, `SIGNATURES_URL` | localhost ports | Services |
| `MEMBERS_SIGNED_REDIRECT_URL` | empty | Page shown after signing |
| `MEMBER_PURGE_DELAY`, `MEMBER_PURGE_INTERVAL` | `360h`, `1h` | Departure to erasure; job period |
| `MEMBERSHIP_RENEWAL_INTERVAL` | `6h` | Renewal job |
| `MEMBERSHIP_TERM_START_MONTH` | `9` | First month of the school year |
| `MEMBER_DEFAULT_STATUS` | `active` | Status of a new member |

It also needs the KEK variables.
