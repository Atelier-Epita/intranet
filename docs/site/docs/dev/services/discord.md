---
title: discord
description: Discord bot — servers, role synchronisation, public events and account linking.
---

# discord

One Discord application for several servers (guilds). It gives linked members the Discord roles that match their
intranet roles, publishes public events, and links accounts. The synchronisation goes one way, from the intranet to
Discord. It stores no name, e-mail or Discord token.

OpenAPI: [discord](/dev/api/discord). Decision: `docs/specs/decisions/2026-12-20-discord.md`.

## Permissions

| Action | Permission |
|---|---|
| Whether the integration is on | Signed-in user |
| Read a server: channels, roles, members, events, mappings | `discord.guild.read` |
| Settings, role mappings, resynchronise | `discord.guild.update` |
| See pending servers, install link | `discord.guild.authorize` |
| Authorize, revoke a server | `discord.guild.authorize` (sensitive) |
| Link one's own account | User session |

`read` and `update` can be granted on one server.

## Servers

| Status | Meaning |
|---|---|
| `pending` | The bot is there, and does nothing |
| `authorized` | Roles are synchronised; events too when `event_sync` is on |
| `revoking` | The bot removes its roles and events; retried if interrupted |

The install link asks for `VIEW_CHANNEL`, `MANAGE_ROLES`, `CREATE_EVENTS` and `MANAGE_EVENTS`.

## Roles

A mapping links one global intranet role, the default one included, to Discord roles.

- The bot only removes roles that it gave itself. A role given by hand is never touched.
- A role it gave and someone removed by hand is given again.
- Roles above the bot, managed by another integration, or with an administration or moderation permission are refused
  (422). A role that gains such a permission is taken back.

It runs after a link, a mapping change, a role or assignment change, an arrival on the server, and at each
reconciliation. Unlinking, deleting or erasing a member removes the roles, then the link.

## Events

Only the public API of [events](./events.md) is read. The next occurrence of each public event is published when it
starts within `DISCORD_SYNC_WINDOW`, with a link to the public page. It is updated or deleted with the event, and
created again if someone deletes it on Discord. An occurrence that already started is skipped.

## Account linking

`POST /v1/discord/me/link` returns the Discord login page (scope `identify`, PKCE, valid 10 minutes). Discord returns
to the web app, which posts the code to `/me/link/callback`. Only the Discord ID is kept, and it can be linked to one
member only (409).

## Jobs

| Job | Work |
|---|---|
| `discord-gateway` | One replica stays connected to Discord |
| `discord-reconcile` | Every `DISCORD_RECONCILE_INTERVAL`: servers, roles, events, interrupted revocations |

Every write is audited: `discord.guild.*`, `role_mapping.*`, `member_role.*`, `event.*`, `link.*`.

## Data

Database `discord`: `guilds`, `role_mappings`, `managed_roles` (roles given by the bot), `links`, `link_states`,
`synced_events`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Reads roles from authz |
| `EVENTS_URL` | `http://localhost:8086` | Public events |
| `PUBLIC_WEB_URL` | `http://localhost:5173` | Links to events |
| `DISCORD_BOT_TOKEN` | empty | Empty turns the integration off: `enabled: false`, 503 elsewhere |
| `DISCORD_APPLICATION_ID`, `DISCORD_CLIENT_SECRET` | required with a token | Discord application |
| `DISCORD_REDIRECT_URL` | required with a token | `<web>/app/profile/discord/callback` |
| `DISCORD_SYNC_WINDOW` | `360h` | Events published in advance, 62 days at most |
| `DISCORD_RECONCILE_INTERVAL` | `15m` | Reconciliation |

To set it up, create an application in the [developer portal](https://discord.com/developers/applications), turn on
*Server Members Intent*, add the redirect URL, then set the three `DISCORD_` credentials.
