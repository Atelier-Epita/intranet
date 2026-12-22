---
title: API reference
description: Public REST API of Atelier Intranet, generated from each service's OpenAPI specification.
slug: /dev/api
---

# API reference

The [gateway](../services/gateway.md) serves the public API under `https://api.atelier-maker.fr/v1/*`
(`http://localhost:8080` locally). The pages below are generated at build time from
`services/<name>/openapi.yaml`.

| Service | Prefix |
|---|---|
| [gateway](/dev/api/gateway) | `/v1/auth` |
| [authz](/dev/api/authz) | `/v1/authz`, `/v1/public/settings` |
| [members](/dev/api/members) | `/v1/members` |
| [audit](/dev/api/audit) | `/v1/audit` |
| [files](/dev/api/files) | `/v1/files` |
| [inventory](/dev/api/inventory) | `/v1/inventory` |
| [events](/dev/api/events) | `/v1/events`, `/v1/public/events`, `/v1/public/calendar` |
| [borrowing](/dev/api/borrowing) | `/v1/borrowing` |
| [projects](/dev/api/projects) | `/v1/projects` |
| [sales](/dev/api/sales) | `/v1/sales` |
| [finance](/dev/api/finance) | `/v1/finance` |
| [bank-sync](/dev/api/bank-sync) | `/v1/bank` |
| [notifications](/dev/api/notifications) | `/v1/notifications` |
| [search](/dev/api/search) | `/v1/search` |
| [devices](/dev/api/devices) | `/v1/devices` |
| [discord](/dev/api/discord) | `/v1/discord` |
| [shortlinks](/dev/api/shortlinks) | `/v1/shortlinks` |

Two internal APIs are written by hand: [authz RPC](./rpc-authz.md) and [vision](./vision.md). The internal routes of
[signatures](../services/signatures.md#internal-api) are on its page.

## Conventions

- **Authentication**: session cookie, or `Authorization: Bearer <API key>`. See [access levels](./access-levels.md).
- **Errors, lists, request ID**: see [REST conventions](../architecture/communication.md#rest-conventions). A 429
  answer carries `Retry-After`.
- **Browsers**: an unsafe method with a session must come from an origin of `WEB_ORIGINS`.
- **Admin mode**: send `X-Atl-Admin-Mode: 1`.
- **Resources** are named in permissions by their [ARN](../../guide/roles/index.md#ressources-arn).
