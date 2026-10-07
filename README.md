# Atelier Intranet

ERP / intranet of L'Atelier, the EPITA makerspace association. Specs live in [`docs/specs`](docs/specs/project.md).

## Requirements

Go 1.27, Node 22 + pnpm 11, Docker with compose.

## Quick start

```sh
make hooks          # git hooks (lint + conventional commits)
make up             # MongoDB, Kafka, Valkey, Permify, immudb, Garage (S3)
cd web && pnpm install && pnpm dev   # http://localhost:3000
```

Run the Go services from the repository root (each reads its config from env vars, see `docker-compose.yml`
for local values and `docs/dev/phase1-contracts.md` for ports):

```sh
go run ./services/authz/cmd/authz
go run ./services/gateway/cmd/gateway
```

Local login: `admin` / `admin` (dev login, development only). Keycloak and OpenSearch: `make up-full`.

## Common tasks

`make help` lists every target: `lint`, `test`, `test-short`, `cover`, `build`, `images`, `generate`, `security`.

## Layout

`pkg/` shared Go libraries · `services/` microservices · `proto/` internal RPC · `web/` frontend ·
`docs/` specs and documentation · `tools/` dev tooling · `dev/` local stack configuration.
