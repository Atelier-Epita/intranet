---
title: Quick start
description: Requirements, first run, compose profiles, ports, make targets and common env vars.
---

# Quick start

## Requirements

- Go 1.27 (workspace `go.work`: one module per service, plus `pkg` and `tools`)
- Node 22 and pnpm 11 (web app and this site)
- Docker with compose
- [Typst](https://github.com/typst/typst/releases) 0.15, only to run or test `services/finance`
- Python 3.14 and [uv](https://docs.astral.sh/uv/), only for `services/vision`

## First run

```bash
make hooks                                      # git hooks (lint, commit message)
docker compose --profile apps up -d --build     # infrastructure, services and web app
```

Open http://localhost:3000 and log in with `admin` / `admin`.

To work on one part only, start the infrastructure with `make up`, then run what you need from the repository
root. The local values of every variable are in `docker-compose.yml`:

```bash
export APP_ENV=development PRINCIPAL_PUBLIC_KEY=Y4UZIWZQa9/4q4wnuiWStDqLvrpaKIr8hZPgNyzq2uE=
go run ./services/authz/cmd/authz
PRINCIPAL_SIGNING_KEY=ZGV2LW9ubHktZWQyNTUxOS1zZWVkLTMyLWJ5dGVzISE= AUTH_DEV_LOGIN=true \
  go run ./services/gateway/cmd/gateway
cd web && pnpm install && pnpm dev
```

The **dev login** exists only with `APP_ENV=development` and `AUTH_DEV_LOGIN=true`; the gateway refuses to
start with it in production. Its user has the ID `00000000-0000-4000-8000-000000000001` and the seeded
**Bureau** role. Its session starts stepped up, so sensitive actions work for 15 minutes; then
`GET /v1/auth/step-up` renews it without a second factor.

To use the stack from another machine, copy `.env.example` to `.env`, set `PUBLIC_HOST` to the host name or
IP of the machine and `DEV_BIND=0.0.0.0`, then rebuild the web image. The stack uses public development secrets:
only do this on a network you trust.

:::caution Resetting local data
Old local data is not migrated when a stored value changes. Wipe the volumes with `docker compose down -v`.
:::

## Compose profiles

| Profile | Starts | Command |
|---|---|---|
| *(default)* | MongoDB (replica set `rs0`), Kafka, Valkey, PostgreSQL, Permify, immudb, Garage and its buckets | `make up` |
| `apps` | gateway, web, mcp and every service except `signatures`, plus OpenSearch and Mailpit | `docker compose --profile apps up -d --build` |
| `keycloak` | Keycloak, realm `atelier` imported from `dev/keycloak` | `make up-full` |
| `search` | OpenSearch alone | `make up-full` |
| `signing` | Documenso, `signatures`, Mailpit | `docker compose --profile signing up -d` |
| `monitoring` | Alloy, Loki, Tempo, Prometheus, Alertmanager, Grafana | `make up-monitoring` |

Development secrets are defaults in `docker-compose.yml`. Never reuse them.

## Ports

| Component | Port | Component | Port |
|---|---|---|---|
| web | 3000 | MongoDB | 27017 |
| gateway | 8080 | Kafka (from the host) | 19092 |
| mcp | 8096 | Valkey | 6379 |
| Keycloak | 8180 | Permify | 3476 (HTTP), 3478 (gRPC) |
| Garage (S3) | 3900 | immudb | 3322 |
| Documenso | 3005 | OpenSearch | 9200 |
| Grafana (`admin` / `admin`) | 3001 | Prometheus | 9091 |
| Mailpit | 8025 | | |

Every port is published on `127.0.0.1` only. `DEV_BIND` changes it for the left column. The ports of the services
are in the [service list](./services/index.md).

## Make targets

| Target | Purpose |
|---|---|
| `make help` | List the targets |
| `make hooks` | Install the git hooks |
| `make up`, `up-full`, `up-monitoring`, `down` | Start or stop the stack (`down` leaves the `signing` profile running) |
| `make generate` | Lint the proto files and regenerate `pkg/gen` |
| `make lint` | golangci-lint, Biome and the web type check |
| `make test` / `make test-short` | Every test (needs Docker) / Go unit tests only |
| `make cover` | Go coverage per module |
| `make build` / `make images` | Service binaries in `bin/` / local Docker images |
| `make validate-facturx` | Check sample invoices with veraPDF and Mustang |
| `make security` | govulncheck, gosec, trivy, semgrep (release time, slow) |

## Environment variables

Configuration comes from env vars only. These are common to the Go services; each
[service page](./services/index.md) lists the variables of its own.

| Variable | Default | Description |
|---|---|---|
| `APP_ENV` | `production` | `development`, `test` or `production` |
| `HTTP_ADDR` | port of the service (audit: `:8080`) | API listener |
| `METRICS_ADDR` | see the [service list](./services/index.md) | Private `/metrics` listener |
| `LOG_LEVEL` | `info` | slog level |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | empty | Enables trace export |
| `PRINCIPAL_PUBLIC_KEY` | required | Base64 Ed25519 key of the gateway |
| `PRINCIPAL_SERVICE_KEYS` | empty | Public keys of the services, `name=key,…`; required in production, see [Identity](./architecture/identity.md#principal-token) |
| `KAFKA_BROKERS` | `localhost:19092` | Comma-separated brokers |
| `KAFKA_TLS`, `KAFKA_CA_FILE` | `false`, empty | TLS of Kafka; required in production |
| `KAFKA_SASL_USERNAME`, `KAFKA_SASL_PASSWORD` | empty | SCRAM-SHA-512 credentials; required in production |
| `INTERNAL_CA_FILE` | empty | PEM authorities trusted by `https` calls between services, next to the system ones |
| `ALLOW_INSECURE_INTERNAL` | `false` | Accepts clear or unauthenticated Kafka and Valkey in production; only when the cluster encrypts and restricts its traffic |
| `AUTHZ_URL` | `http://localhost:8081` | authz RPC |
| `MONGO_URI` | `mongodb://localhost:27017/?directConnection=true` | MongoDB |
| `MONGO_DATABASE` | service name (`bank` for bank-sync) | Database of the service |

`KAFKA`, `VALKEY`, `PERMIFY` and `IMMUDB` also accept `<name>_TLS_SERVER_NAME`, and `<name>_CLIENT_CERT_FILE` with
`<name>_CLIENT_KEY_FILE`. MongoDB takes its TLS options in `MONGO_URI`.

Some services also need these groups:

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required where used | Base64 Ed25519 seed: gateway, and services that act on their own. One per service in production |
| `CRYPTO_KEK_SOURCE` | `env` | `env` or `barbican` |
| `CRYPTO_KEK` | required with `env` | Base64 32-byte key |
| `CRYPTO_KEK_DECRYPT` | empty | With `env`: previous base64 keys, comma-separated, that only decrypt during a rotation |
| `OS_AUTH_URL`, `OS_APPLICATION_CREDENTIAL_ID`, `OS_APPLICATION_CREDENTIAL_SECRET`, `CRYPTO_KEK_BARBICAN_SECRET_ID` | required with `barbican` | Barbican access; `OS_REGION_NAME` is optional |
| `CRYPTO_KEK_BARBICAN_DECRYPT_SECRET_IDS` | empty | With `barbican`: secret IDs of the previous keys, comma-separated, that only decrypt during a rotation |
| `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | required where used | S3 access |
| `S3_REGION` | `garage` | S3 region |
| `S3_PUBLIC_ENDPOINT` | `S3_ENDPOINT` | Host of the URLs given to browsers |

With `go run`, give audit its own port (`HTTP_ADDR=:8083`), and set `METRICS_ADDR` for gateway, authz, members
and audit, which all default to `:9090`.

## Tests

Integration tests start MongoDB and Kafka containers, or use `MONGO_TEST_URI` and `KAFKA_TEST_BROKERS`.
`go test -short ./...` skips them. The coverage target is 85–90 %; the CI fails under 85 %.

## This site

```bash
cd docs/site && pnpm install
pnpm start      # French; pnpm start:en for English
pnpm build      # generates the API pages, then builds both languages
```
