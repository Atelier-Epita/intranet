---
title: Identity and principal token
sidebar_label: Identity
description: Identifiers, callers, the signed principal token, sessions and step-up.
---

# Identity and principal token

Users are identified by their Keycloak ID; everything else by a ULID. People without an account (borrowers) are
external persons of the [borrowing](../services/borrowing.md) service.

## Callers

| Caller | Credential | Kind |
|---|---|---|
| Browser | `atl_session` cookie; OAuth tokens stay on the server | `user` |
| AI assistant | Keycloak access token accepted by `OAUTH_AUDIENCES` | `user`, marked `bearer` |
| Script or device | `Authorization: Bearer atl_<prefix>_<secret>` | `api_key`, owned by a user, a project or a device |
| Service | Token signed with its own `PRINCIPAL_SIGNING_KEY` | `service` |
| Personal calendar feed | Token signed by events for the absent owner | `delegated` |
| Nobody | none | `anonymous` |

## Principal token

The gateway removes every `X-Atl-*` header sent by the client, authenticates the caller and signs
`X-Atl-Principal`: an Ed25519 JWT, issuer `atl-gateway`, audience `atl-internal`, valid 2 minutes. Services verify it
and trust no other identity header. They forward the same token to authz.

The header `kid` names the signer: `gateway` (also when it is absent) or a service. Each has its own key, and a
key only proves what its holder may say:

| Signer | Key | May assert |
|---|---|---|
| gateway | `PRINCIPAL_PUBLIC_KEY` | Users, API keys, anonymous callers, admin mode, step-up, and the service `gateway` |
| a service | its entry of `PRINCIPAL_SERVICE_KEYS` (`name=key,…`) | Itself, with none of the claims of a user |
| events | the same | Also `delegated`: only the authz lookups that hide events accept it, without step-up nor admin mode |

An unknown signer is refused. Production needs `PRINCIPAL_SERVICE_KEYS`, and a service refuses to start when two keys are
equal or when its own does not match its entry. In development the list may be empty: one key then signs everything,
under the same rules.

| Claim | Meaning |
|---|---|
| `sub`, `kind` | Caller ID and kind |
| `owk`, `owid` | Owner of an API key |
| `adm` | Admin mode requested (`X-Atl-Admin-Mode: 1`) |
| `bearer` | User authenticated by a bearer token, not by a session |
| `acr`, `auth_time` | Last step-up |
| `ip`, `rid` | Client address and request ID |
| `dlg` | Service acting for a `delegated` user |

:::caution A key is not its owner
Rights a person has without a permission (own profile, inbox, documents they created) are for signed-in users.
Use `SessionUserID()` for them; `UserID()` also returns the owner of an API key.
:::

## Step-up

Sensitive permissions need a second factor validated less than 15 minutes ago (`STEP_UP_MAX_AGE`). Factors are TOTP
apps and WebAuthn keys registered in the intranet; Keycloak only does the Google login.

1. The web app calls `POST /v1/auth/step-up/challenge`; the gateway asks authz for the factors of the user.
2. It sends the code or the assertion to `POST /v1/auth/step-up/verify`.
3. The gateway renews the session with the ACR `passkey` and the new time.

A login never counts as a step-up: the `acr` and `auth_time` of Keycloak are ignored.

Five failures in 5 minutes lock the verification. API keys and bearer tokens never carry a step-up, and bearer
tokens cannot register a factor. The rules are in [authz](../services/authz.md#second-factors).

## Sessions

Sessions live in Valkey under a hash of their ID: 2 hours idle, 12 hours at most. The cookie `atl_login` ties a
pending login to the browser that started it, so a callback URL is useless elsewhere. Unsafe methods need an
allowed `Origin` or `Referer`, except for API keys.
