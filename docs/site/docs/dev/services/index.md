---
title: Services
description: Role, ports, storage and dependencies of every service.
---

# Services

| Service | Role | HTTP | Metrics | Storage | Calls |
|---|---|---|---|---|---|
| [gateway](./gateway.md) | Public entry point: sessions, API keys, rate limits, routing | 8080 | 9090 | Valkey | authz, Keycloak, every routed service |
| [authz](./authz.md) | Permissions, roles, API keys, second factors, settings | 8081 | 9090 | MongoDB, Permify | Keycloak |
| [members](./members.md) | Profiles, account creation, terms, trainings | 8082 | 9090 | MongoDB | Google Workspace, Keycloak, files, signatures |
| [audit](./audit.md) | Audit log and its query API | 8083 | 9090 | immudb, MongoDB | – |
| [files](./files.md) | Attachments of every module | 8084 | 9184 | MongoDB, S3 | the service owning each file |
| [inventory](./inventory.md) | Items, stock, locations, maintenance, issues, labels | 8085 | 9185 | MongoDB | – |
| [events](./events.md) | Calendar, public feeds, Google Calendar | 8086 | 9186 | MongoDB | Google Calendar |
| [borrowing](./borrowing.md) | Borrowing sheets, external borrowers | 8087 | 9187 | MongoDB, S3 | inventory, files, vision, signatures |
| [projects](./projects.md) | Projects, presets, members, needs, costs, production | 8088 | 9188 | MongoDB | authz REST, inventory, sales |
| [notifications](./notifications.md) | Inbox, e-mail, webhooks, alerts | 8089 | 9189 | MongoDB | members, SMTP, Discord |
| [vision](./vision.md) | Card reading, QR detection (Python) | 8090 | on 8090 | – | – |
| [finance](./finance.md) | Quotes, invoices, payments, purchases, accounting | 8091 | 9191 | MongoDB | files, signatures, authz REST |
| [bank-sync](./bank-sync.md) | Read-only bank accounts and transactions | 8092 | 9192 | MongoDB | Wise, Enable Banking |
| [search](./search.md) | Search bar | 8093 | 9193 | OpenSearch, MongoDB | the services it indexes |
| [devices](./devices.md) | Machines, print jobs, 3D printers | 8094 | 9194 | MongoDB | authz REST, inventory, projects, Moonraker |
| [sales](./sales.md) | Catalogue, promotions, orders | 8095 | 9195 | MongoDB | finance, projects, inventory, files |
| [mcp](./mcp.md) | Server for AI assistants | 8096 | 9196 | – | gateway, Keycloak |
| [signatures](./signatures.md) | Electronic signature | 8097 | 9197 | MongoDB | Documenso, files |
| [discord](./discord.md) | Discord bot | 8098 | 9198 | MongoDB | Discord, events |
| [shortlinks](./shortlinks.md) | Short share links | 8099 | 9199 | MongoDB | – |
| web | Web app, see `web/README.md` | 3000 | – | – | gateway |

- Every service that checks permissions also calls authz over [RPC](../api/rpc-authz.md).
- Ports are the defaults of the code. Audit defaults to 8080 and gets 8083 in compose; compose and Helm put every
  metrics listener on 9090.
- Services with MongoDB also use Kafka, for their events and audit records.

Each page lists only what is specific to the service. The common variables are in the
[quick start](../quick-start.md#environment-variables), the topics in [Kafka topics](../architecture/kafka.md).
