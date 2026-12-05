---
title: bank-sync
description: Read-only bank synchronisation - Wise, Enable Banking (LCL) and mock providers, encrypted credentials, consent tracking, transactions for finance.
---

# bank-sync

**Status**: implemented (`services/bank-sync`, contract: `docs/dev/phase4-contracts.md`, Bank-sync service; specs:
`features.md` "Money"). Runs in the `apps` profile of `docker-compose.yml` on port 8092 (`BANK_PROVIDERS=mock` by
default) and is reached through the gateway route `/v1/bank`.

**Role**: synchronises the association bank accounts per site, read-only: accounts, balance snapshots and booked
transactions. It publishes every new transaction on `bank.transaction.v1` for [finance](./finance.md)
(payment matching) and tracks consent expiry.

**Limits**: no payment initiation, no matching (finance does it), no notification delivery (events only). IBANs
are stored masked (last 4 characters). Amounts are integer minor units assuming 2 decimals.

## Providers

All providers implement one interface (`internal/provider`): `Start` (token check or authorisation URL),
`Complete` (redirect code → session), `Accounts` (with balances), `Transactions` (booked, by date range) and
`Revoke`. HTTP calls use a per-request timeout (`BANK_HTTP_TIMEOUT`), retry network errors, `429` and `5xx` with
exponential backoff (honouring `Retry-After`, max 30 s) and never log requests, bodies or credentials.

| Provider | Flow | Data |
|---|---|---|
| `wise` | Read-only API token (personal or business) entered once, validated with `GET /v2/profiles` | `GET /v4/profiles/{id}/balances?types=STANDARD` (one account per balance, reference `profile/balance/currency`), `GET /v1/profiles/{id}/balance-statements/{balanceId}/statement.json` in 180-day windows (`referenceNumber` = transaction ID) |
| `enablebanking` | Application JWT (RS256, `kid` = application ID, `iss` `enablebanking.com`, `aud` `api.enablebanking.com`, 1 h) on every call; `POST /auth` → bank consent URL; `POST /sessions` with the code → session and consent `valid_until` | `GET /sessions/{id}`, `GET /accounts/{uid}/details` and `/balances` (booked balance preferred), `GET /accounts/{uid}/transactions?date_from&date_to` following `continuation_key` (status `BOOK` only; ID = `entry_reference`, else `transaction_id`, else a content hash) |
| `mock` | Active at once; with an `institution` it returns an authorisation URL pointing straight to the callback (to exercise the consent flow locally) | Two EUR accounts, 0–2 transactions per day derived from the account and the date (stable IDs, some remittances quote invoice numbers), 90-day consent |

**Wise strong customer authentication**: balance statements of EU/UK profiles require SCA. Wise answers `403` with
`x-2fa-approval-result: REJECTED` and a one-time token in `x-2fa-approval`; the provider signs it (RSA SHA-256,
`WISE_SCA_PRIVATE_KEY`, whose public key must be uploaded in the Wise account settings) and replays the call with
`x-2fa-approval` and `X-Signature`. Without a key the sync fails with `ErrSCA`.

:::caution Verified against fakes only
Both real providers are implemented from their public documentation and tested against `httptest` fakes of the
documented endpoints (JWT and SCA signatures verified). They have not been exercised with real credentials: check
field names (Wise statement details, Enable Banking `accounts` shape) and the Enable Banking redirect URL
registration on the first real connection.
:::

### Enable Banking application

Register an application in the [Enable Banking control panel](https://enablebanking.com/cp/applications) and keep
the generated private key (`ENABLEBANKING_PRIVATE_KEY`) and application ID (`ENABLEBANKING_APP_ID`). Whitelist the
redirect URL `<web origin>/finance/bank/callback` (`http://localhost:3000/finance/bank/callback` in development,
the value of `BANK_REDIRECT_URL` elsewhere); it must match exactly. Without a signed contract, create a production
application and use *Activate by linking accounts*: the application then runs in restricted mode and the API only
returns the accounts linked there (any other account of the same consent is dropped, giving an empty account list).
Each bank connection of the intranet (one per bank login, any number of accounts, any number per site) is a separate
consent that must be renewed before its `valid_until` (at most 180 days).

## Connections

Fields: `id`, `site_id`, `provider`, `name`, `institution` (`{name, country}`, aggregators), `status`
(`pending` → `active` → `expired` | `error`, `deleted`), `auth_url` (while pending), `expires_at` (consent end,
none for Wise tokens), `last_sync_at`, `last_sync_error` (`consent` | `credentials` | `unavailable`, never provider
messages), `created_by`.

- **Credentials** (Wise token, Enable Banking session ID) are sealed with `cryptox.Keyring`, subject = connection
  ID, and never returned. Deleting a connection revokes the provider session (best effort), **crypto-shreds** the
  key and soft-deletes the connection; its accounts become `disconnected` and keep their transactions.
- **Consent flow**: the state is `<connection id>.<32 random bytes>`; only its SHA-256 is stored, valid
  `BANK_CONSENT_STATE_TTL`. The bank redirects the browser to `BANK_REDIRECT_URL?code=…&state=…` (a web page,
  because Enable Banking only accepts registered redirect URLs); the page reads the connection ID from the state
  and calls `GET /v1/bank/connections/{id}/callback?code=&state=`. `?error=` from the bank answers
  `400 authorisation_failed`.
- **Consent expiry**: the lease job `bank-sync-consents` (every `BANK_CONSENT_CHECK_INTERVAL`) publishes
  `bank.connection.consent_expiring` once, `BANK_CONSENT_NOTICE` (7 days) before `expires_at`, and moves expired
  connections to `expired` with `bank.connection.consent_expired`. A provider refusing the consent during a sync
  has the same effect. Renewal = `POST /v1/bank/connections/{id}/reconnect`: a new consent for the same institution
  (the state, `auth_url` and the callback are reused; the current session keeps serving until the callback
  replaces it, then it is revoked). Aggregators issue new account references per session, so a renewed account is
  matched to its existing record by masked IBAN and currency: accounts, history and `synced_until` are kept. Token
  providers (Wise) answer `409 not_renewable`.

## Synchronisation

The lease job `bank-sync-run` (every `BANK_SYNC_INTERVAL`, default 6 h) and `POST /v1/bank/connections/{id}/sync`
synchronise active connections; a per-connection lease (`bank-sync-connection-<id>`, 30 min) prevents concurrent
runs (`409 sync_in_progress`). For each provider account:

1. upsert the account (`connection_id` + provider reference unique), masked IBAN, currency, balance snapshot;
2. read transactions from `synced_until - BANK_SYNC_OVERLAP` (3 days, late bookings) or, on the first run,
   `today - BANK_SYNC_LOOKBACK` (90 days), to today;
3. skip provider IDs already imported for the account (unique index `account_id` + `provider_id`), insert the new
   ones oldest first by batches of 500, each batch in one transaction with its `bank.transaction.imported` events
   and an audit record; the last batch advances `synced_until`.

Provider errors are recorded on the connection (`last_sync_error`) and do not stop the periodic run.

## Authorization

`finance.account.read` and `finance.account.manage` are sensitive (step-up). authz maps `finance.account.*` to the
Permify entity `finance_account`, so:

| Resource | Check |
|---|---|
| account | `finance.account.read` on `atl:finance:<site>:account/<id>`, parent `atl:settings:<site>:site/<site>` |
| connection (read) | `finance.account.read` on the site ARN `atl:settings:<site>:site/<site>` |
| connection (create, delete, callback, sync) | `finance.account.manage` on the site ARN |
| lists | Lookup scope of `finance.account.read` (sites; account IDs for accounts and transactions) |

Connections have no Permify entity of their own: they are always checked at site level (their ARN
`atl:finance:<site>:connection/<id>` is only the audit resource). Unreadable resources answer `404`; step-up and
admin-mode denials are returned as is. An empty Lookup scope (e.g. no step-up) yields an empty list, or the site
check denial when `site` is given.

## API

All routes need an authenticated caller; see the [API reference](../api/index.md).

| Method | Path | Description |
|---|---|---|
| GET | `/v1/bank/connections?site&status` | connections (ascending ID cursor) |
| POST | `/v1/bank/connections` | `{site_id, provider, name, token?, institution?}` → `201` (active or pending with `auth_url`) |
| GET | `/v1/bank/connections/{id}` | one connection |
| DELETE | `/v1/bank/connections/{id}` | revoke, shred, soft delete → `204` |
| GET | `/v1/bank/connections/{id}/callback?code&state` | complete the consent flow |
| POST | `/v1/bank/connections/{id}/reconnect` | new consent for an expiring, expired or rejected connection → connection with a fresh `auth_url` |
| POST | `/v1/bank/connections/{id}/sync` | synchronise now → `{accounts, imported}` |
| POST | `/v1/bank/connections/{id}/backfill` | `{from}` (`YYYY-MM-DD`, at most 10 years back): import the history since `from` in provider calls of at most 90 days, same lease and de-duplication as a sync, `synced_until` only moves forward → `{accounts, imported}`; `422` for an invalid range |
| GET | `/v1/bank/accounts?site&connection&status` | accounts (ascending ID cursor) |
| GET | `/v1/bank/accounts/{id}` | one account |
| GET | `/v1/bank/transactions?site&account&from&to&direction` | transactions, newest booking date first (cursor on booking date + ID) |

## Events

| Direction | Topic | Content |
|---|---|---|
| out | `bank.transaction.v1` | `bank.transaction.imported` `{transaction_id, account_id, site_id, amount_cents, currency, booking_date, counterparty, remittance}` (subject = transaction ID) |
| out | `bank.connection.v1` | `created`, `authorized`, `consent_expiring`, `consent_expired`, `deleted`: `{connection_id, site_id, provider, status, expires_at?}` |
| out | `audit.records.v1` | writes (`bank.connection.create` / `authorize` / `delete` / `sync` / `expire` / `notify_expiring`, `bank.account.sync`) and every read (`bank.connection.list` / `read`, `bank.account.list` / `read`, `bank.transaction.list`), IDs only |

The contract names the consent events `bank.consent.expiring` / `bank.consent.expired`; they are published as
`bank.connection.consent_expiring` / `consent_expired` so that they stay on `bank.connection.v1` (the outbox derives
the topic from the first two segments of the type).

## Data (MongoDB `bank`)

| Collection | Content |
|---|---|
| `connections` | connections with the sealed credential and state hash |
| `accounts` | accounts (unique `connection_id` + `ref`) |
| `transactions` | transactions (unique `account_id` + `provider_id`; `account_id` / `site_id` + `booking_date` + `_id`) |
| `data_keys` | keyring data keys (one per connection, deleted on shred) |
| `outbox`, `locks` | pending Kafka messages, leases |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8092` | Listen address |
| `METRICS_ADDR` | `:9192` | Prometheus listener |
| `MONGO_URI`, `MONGO_DATABASE` | `mongodb://localhost:27017/?directConnection=true`, `bank` | MongoDB |
| `KAFKA_BROKERS` | `localhost:19092` | Outbox relay |
| `PRINCIPAL_PUBLIC_KEY` | required | Verifies `X-Atl-Principal` |
| `AUTHZ_URL` | `http://localhost:8081` | authz ConnectRPC |
| `CRYPTO_KEK_SOURCE`, `CRYPTO_KEK` | `env`, required | Keyring KEK (or Barbican) |
| `BANK_PROVIDERS` | `mock` | enabled providers: `mock`, `wise`, `enablebanking` |
| `BANK_SYNC_INTERVAL` | `6h` | periodic sync |
| `BANK_SYNC_LOOKBACK` | `2160h` | history read on the first sync |
| `BANK_SYNC_OVERLAP` | `72h` | re-read window before the last synced date |
| `BANK_CONSENT_CHECK_INTERVAL` | `1h` | consent expiry job |
| `BANK_CONSENT_NOTICE` | `168h` | `consent_expiring` notice |
| `BANK_CONSENT_DURATION` | `2160h` | consent requested from aggregators (max 180 days) |
| `BANK_CONSENT_STATE_TTL` | `1h` | time to complete a consent flow |
| `BANK_REDIRECT_URL` | `http://localhost:3000/finance/bank/callback` | web callback page |
| `BANK_HTTP_TIMEOUT` | `30s` | provider request timeout |
| `WISE_API_URL` | `https://api.wise.com` | sandbox: `https://api.sandbox.transferwise.tech` |
| `WISE_SCA_PRIVATE_KEY` | — | PEM (or base64 PEM) RSA key signing SCA challenges |
| `ENABLEBANKING_API_URL` | `https://api.enablebanking.com` | API base URL |
| `ENABLEBANKING_APP_ID`, `ENABLEBANKING_PRIVATE_KEY` | required with `enablebanking` | application ID (JWT `kid`) and its RSA private key (PEM or base64 PEM) |
| `ENABLEBANKING_PSU_TYPE` | `business` | `business` or `personal` |

Plus the common `APP_ENV`, `LOG_LEVEL`, `OTEL_EXPORTER_OTLP_ENDPOINT` (see
[environment variables](../quick-start.md#environment-variables)).
