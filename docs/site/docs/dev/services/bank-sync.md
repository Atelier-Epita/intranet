---
title: bank-sync
description: Read-only synchronisation of bank accounts with Wise and Enable Banking.
---

# bank-sync

Reads the accounts, balances and booked transactions of the association, per site, and publishes each new
transaction for [finance](./finance.md). It never initiates a payment. IBANs are stored masked, and amounts assume
two decimals.

OpenAPI: [bank-sync](/dev/api/bank-sync).

## Permissions

| Action | Permission |
|---|---|
| Read connections, accounts, transactions | `finance.account.read` on the site or the account; every read is audited |
| Create, renew, complete, synchronise, backfill, delete a connection | `finance.account.manage` on the site (sensitive) |

## Providers

| Provider | Access |
|---|---|
| `wise` | Read-only API token. European profiles also need `WISE_SCA_PRIVATE_KEY`, whose public key is uploaded to Wise |
| `enablebanking` | Consent given on the website of the bank, 180 days at most |
| `mock` | Fake accounts, refused in production; with an `institution`, it plays the consent flow |

:::caution
Wise and Enable Banking were tested against fakes of their documented API, not with real accounts.
:::

For Enable Banking, register an application in its
[control panel](https://enablebanking.com/cp/applications) and add the exact value of `BANK_REDIRECT_URL`. Without a
contract, use *Activate by linking accounts*: only the accounts linked there are returned.

## Connections

| Status | Meaning |
|---|---|
| `pending` | Waiting for the consent at `auth_url` |
| `active` | Synchronised |
| `expired` | Consent over: renew it |
| `error` | See `last_sync_error`: `consent`, `credentials` or `unavailable` |
| `deleted` | Credential destroyed; accounts and transactions are kept |

1. `POST /v1/bank/connections` returns `auth_url`.
2. The bank sends the browser back to `BANK_REDIRECT_URL` with `code` and `state`.
3. That page calls `GET /v1/bank/connections/{id}/callback`. The state is valid once, for `BANK_CONSENT_STATE_TTL`.

`reconnect` renews a consent and keeps the accounts and history, matched by masked IBAN and currency. A Wise token
cannot be renewed (409 `not_renewable`).

## Synchronisation

- One run at a time per connection (409 `sync_in_progress`).
- The first run reads `BANK_SYNC_LOOKBACK`; the next ones start `BANK_SYNC_OVERLAP` before the last date. A
  transaction already imported is skipped.
- `backfill` imports the history from a date, up to 10 years back.

| Job | Period | Work |
|---|---|---|
| `bank-sync-run` | `BANK_SYNC_INTERVAL` | Synchronises the active connections |
| `bank-sync-consents` | `BANK_CONSENT_CHECK_INTERVAL` | Warns once before the expiry, then marks the connection expired |

## Events and audit

| Topic | Content |
|---|---|
| out `bank.transaction.v1` | `imported`: account, site, amount, date, and `texts`: counterparty and remittance, encrypted with the KEK |
| out `bank.connection.v1` | `created`, `authorized`, `consent_expiring`, `consent_expired`, `deleted` |
| out `audit.records.v1` | `bank.connection.*`, `bank.account.*`, `bank.transaction.list` |

## Data

Database `bank`: `connections` (sealed credential), `accounts`, `transactions` (sealed counterparty and remittance), `data_keys`, `outbox`,
`locks`. The start seals the transactions that older versions stored in clear.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `BANK_PROVIDERS` | `mock` | `wise`, `enablebanking`, or `mock`, refused with `APP_ENV=production`: set the variable there |
| `BANK_SYNC_INTERVAL` | `6h` | Synchronisation |
| `BANK_SYNC_LOOKBACK`, `BANK_SYNC_OVERLAP` | `2160h`, `72h` | First read, re-read window |
| `BANK_CONSENT_CHECK_INTERVAL`, `BANK_CONSENT_NOTICE` | `1h`, `168h` | Expiry check, notice before the expiry |
| `BANK_CONSENT_DURATION`, `BANK_CONSENT_STATE_TTL` | `2160h`, `1h` | Consent asked for, time to give it |
| `BANK_REDIRECT_URL` | `http://localhost:3000/finance/bank/callback` | Return page |
| `BANK_HTTP_TIMEOUT` | `30s` | Provider calls |
| `WISE_API_URL`, `WISE_SCA_PRIVATE_KEY` | `https://api.wise.com`, empty | Wise; the key is PEM or base64 PEM |
| `ENABLEBANKING_API_URL` | `https://api.enablebanking.com` | Enable Banking |
| `ENABLEBANKING_APP_ID`, `ENABLEBANKING_PRIVATE_KEY` | required with the provider | Application and its RSA key |
| `ENABLEBANKING_PSU_TYPE` | `business` | `business` or `personal` |

It also needs the KEK variables.
