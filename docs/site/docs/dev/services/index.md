---
title: Services
description: Index of the services, ports and implementation status.
---

# Services

| Service | Lang | HTTP port (local) | Metrics | Database | Status |
|---|---|---|---|---|---|
| [gateway](./gateway.md) | Go | 8080 | `METRICS_ADDR` | Valkey | Implemented |
| [authz](./authz.md) | Go | 8081 (+ ConnectRPC) | `METRICS_ADDR` | MongoDB `authz`, Permify | Implemented |
| [members](./members.md) | Go | 8082 | `METRICS_ADDR` | MongoDB `members` | Implemented |
| [audit](./audit.md) | Go | 8083 (compose; code default `:8080`) | `METRICS_ADDR` | immudb | Implemented |
| [vision](./vision.md) | Python | 8090 | on the HTTP port | none | Implemented |
| [files](./files.md) | Go | 8084 | 9184 | MongoDB + S3 | Implemented |
| [inventory](./inventory.md) | Go | 8085 | 9185 | MongoDB | Implemented |
| [events](./events.md) | Go | 8086 | 9186 | MongoDB | Implemented |
| [borrowing](./borrowing.md) | Go | 8087 | 9187 | MongoDB + S3 | In progress (not in compose yet) |
| [projects](./projects.md) | Go | 8088 | 9188 | MongoDB | Implemented |
| [sales](./sales.md) | Go | 8095 | 9195 | MongoDB | In progress (catalogue) |
| [finance](./finance.md) | Go | 8091 | 9191 | MongoDB | Implemented (API, no screens yet) |
| [bank-sync](./bank-sync.md) | Go | 8092 | 9192 | MongoDB | Implemented (API, no screens yet) |
| [notifications](./notifications.md) | Go | 8089 | 9189 | MongoDB | Implemented |
| [search](./search.md) | Go | 8093 | 9193 | OpenSearch + MongoDB | Implemented |
| web | TS | 3000 | — | none | Public pages, members, profile and administration screens |
| [devices](./devices.md) | Go | 8094 | 9194 | MongoDB | Implemented |
| [mcp](./mcp.md) | Go | 8096 | 9196 | none | Implemented (MCP server for AI assistants) |
| [signatures](./signatures.md) | Go | 8097 | 9197 | MongoDB (+ Documenso) | Implemented (compose `signing` profile) |
| [discord](./discord.md) | Go | 8098 | 9198 | MongoDB | Implemented (disabled without `DISCORD_BOT_TOKEN`) |
| [shortlinks](./shortlinks.md) | Go | 8099 | 9199 | MongoDB | Implemented |

The HTTP ports are the code defaults (`HTTP_ADDR`); metrics are served on a private listener
(`METRICS_ADDR`) — `:9090` by default for the phase 1 services, the listed port for the others. All Go services
and vision run in the compose `apps` profile, except borrowing; signatures and Documenso run in `signing`.

Each page describes the service role and limits, its dependencies, its inputs and outputs (HTTP API, RPC,
Kafka), its data and its environment variables. Variables shared by every Go service are listed in the
[quick start](../quick-start.md#environment-variables).
