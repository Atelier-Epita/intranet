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

Whole stack in Docker: `docker compose --profile apps up -d --build`, web UI on http://localhost:3000.
On a remote VM, copy `.env.example` to `.env`, set `PUBLIC_HOST` to the VM host name or IP and rebuild the web
image; web (3000), gateway (8080), MCP server (8096), S3 (3900) and Keycloak (8180) are then reachable from
other machines.

Local login: `admin` / `admin` (dev login, development only). Keycloak and OpenSearch: `make up-full`.
Monitoring (Grafana on http://localhost:3001, `admin` / `admin`): `make up-monitoring`.

API identifiers (enum values, routes) are English since the
[English identifiers](docs/dev/english-identifiers.md) change; data stored with the old French values is not
migrated: reset the local stack with `docker compose down -v` after upgrading.

## Common tasks

`make help` lists every target: `lint`, `test`, `test-short`, `cover`, `build`, `images`, `generate`, `security`.

## Layout

`pkg/` shared Go libraries · `services/` microservices · `proto/` internal RPC · `web/` frontend ·
`docs/` specs and documentation · `tools/` dev tooling · `dev/` local stack configuration.
