---
title: discord
description: Discord bot integration. Guild authorization, intranet role → Discord role sync, public events pushed as Discord scheduled events, account linking.
---

# discord

**Role**: the only Discord client of the intranet, built on
[disgo](https://github.com/disgoorg/disgo) (`v0.20.0`, pinned). One Discord application per deployment
(credentials from env vars), several guilds (servers). It:

- tracks the guilds the bot belongs to; a guild joined is **pending** until an intranet admin
  **authorizes** it (sensitive, step-up), and the bot does nothing in a pending guild;
- maps intranet global roles (default role included) to Discord roles per guild, and gives linked members
  the mapped roles, **only ever removing the roles it added itself**;
- pushes every public event to the authorized guilds with event sync enabled, as Discord scheduled events;
- links an intranet account to a Discord account (OAuth2 `identify`, authorization code + PKCE).

**Limits**: one-way sync (intranet → Discord). It never reads private intranet data: events come from the
public events API, the roles of linked users from the authz RPC `UserRoles`, which only answers the `discord` service principal. It stores no
names, e-mails or Discord usernames (looked up live), never stores member lists, and keeps no Discord user
token. No slash commands, no auto-join (`guilds.join` is not requested).

Spec: `docs/specs/discord.md`. Decision record: `docs/specs/decisions/2026-12-20-discord.md`.

```mermaid
flowchart LR
  W[web] -->|/v1/discord| G[gateway] --> D[discord]
  D -->|REST, bot token| DC[(Discord)]
  DC -->|gateway: GUILD_CREATE / DELETE, GUILD_MEMBER_ADD| D
  D -->|UserRoles, Check, LookupResources| A[authz]
  D -->|GET /v1/public/events| E[events]
  K[(Kafka)] -->|events.event.v1, authz.role.v1, authz.assignment.v1, members.member.v1| D
  D -->|audit.records.v1| K
```

## Guilds

| Status | Meaning |
|---|---|
| `pending` | The bot is a member (invited from Discord or from the intranet "Add to Discord" link). Nothing is done there. |
| `authorized` | Roles are synced; events are pushed when `event_sync` is on (off by default). |
| `revoking` | Being revoked: hidden from lists, nothing new is done there. Only revoke can be retried; the periodic reconcile finishes an interrupted revocation. |

Revoking first marks the guild `revoking`, then removes the roles the bot assigned and the scheduled events it
created, leaves the guild when asked and forgets it and its role mappings. A grant racing with a revocation
is recorded only while the guild is authorized and is undone when the guild status, read again after the
Discord call, is no longer `authorized`; the full reconcile also removes managed roles left in guilds that
are not authorized. When the bot is kicked, the guild is forgotten
(`GUILD_DELETE`, or the periodic discovery when the event was missed).

The install link asks for the scope `bot` and the permissions `VIEW_CHANNEL`,
`MANAGE_ROLES`, `CREATE_EVENTS` and `MANAGE_EVENTS` (`17601044415488`).

## Permissions

| Name | Scope | Sensitive | Checked on |
|---|---|---|---|
| `discord.guild.authorize` | global | yes | `atl:discord:*:guild/<guildID>` (authorize, revoke); `atl:discord:*:guild/*` (pending guilds, install link — holding it is enough to see, step-up is needed to act) |
| `discord.guild.read` | global | no | `atl:discord:*:guild/<guildID>`; guild lists filtered with `LookupResources` |
| `discord.guild.update` | global | no | `atl:discord:*:guild/<guildID>` (settings, role mappings, resync) |

Granting `discord.guild.read` or `discord.guild.update` on `atl:discord:*:guild/<guildID>` delegates one
guild. Linking one's own account only needs a user session (API keys are refused).

## REST API

`/v1/discord`, authenticated; see the [API reference](../api/index.md) (`services/discord/openapi.yaml`).

| Route | Permission |
|---|---|
| `GET /config` | authenticated (`install_url` only for `authorize` holders) |
| `GET /guilds?status=`, `GET /guilds/{guild}` | read (pending: authorize) |
| `POST /guilds/{guild}/authorize`, `POST /guilds/{guild}/revoke` | authorize (step-up) |
| `PATCH /guilds/{guild}`, `POST /guilds/{guild}/resync` | update |
| `GET /guilds/{guild}/channels`, `/roles`, `/members?query=`, `/events` | read (live from Discord, except events) |
| `GET /guilds/{guild}/role-mappings`, `PUT`/`DELETE /guilds/{guild}/role-mappings/{intranetRoleID}` | read / update |
| `GET`, `POST`, `DELETE /me/link`, `POST /me/link/callback` | user session |

## Role sync

For each authorized guild and linked user: desired roles = union of the Discord roles mapped to the user's
intranet global roles (authz `UserRoles`, default role included), restricted to assignable roles (below
the bot's highest role, not managed, not `@everyone`, not privileged; a mapping with another role is refused
with 422). A role is privileged when it carries an administration or moderation permission (`ADMINISTRATOR`,
`MANAGE_GUILD`, `MANAGE_ROLES`, `MANAGE_CHANNELS`, `MANAGE_WEBHOOKS`, `MANAGE_GUILD_EXPRESSIONS`,
`MANAGE_EVENTS`, `MANAGE_THREADS`, `MANAGE_NICKNAMES`, `BAN_MEMBERS`, `KICK_MEMBERS`, `MODERATE_MEMBERS`,
`MENTION_EVERYONE`, `MANAGE_MESSAGES`, `VIEW_AUDIT_LOG`); a mapped role that becomes privileged stops being
assigned and the bot's grants of it are removed.

- A desired role the member lacks is recorded in `managed_roles`, then added on Discord.
- A desired role the member already holds without a record is the admins': it is neither recorded nor
  ever removed.
- A recorded role no longer desired is removed, then forgotten. A recorded role removed by hand on Discord
  is added again (the intranet is the source of truth).
- Discord audit log reason: `Intranet role synchronisation`.

Triggers: link and unlink, mapping change, `authz.assignment.v1` (that user), `authz.role.v1` (full,
coalesced over 10 s), `GUILD_MEMBER_ADD`, the periodic reconcile and `resync`. Unlink, `members.member.deleted`
and `members.member.erased` remove the managed roles, then the link.

## Event sync

Only `GET /v1/public/events?from&to` (busy occurrences skipped) and `GET /v1/public/events/{id}` are read.
For every public event, its **next** occurrence (first one ending after now) is pushed when it starts
within `DISCORD_SYNC_WINDOW` (15 days): a series exists once on Discord, and once that occurrence has ended
the following one replaces it. Discord events are `EXTERNAL`, `GUILD_ONLY`: name (≤ 100), description
(≤ 1000) ending with `<PUBLIC_WEB_URL>/events/<id>`, location (the event location, else that link), start and
end. Content changes update the event (hash of the content pushed); events made private, deleted or out of
the window are deleted. An event deleted by hand on Discord is pushed again on its next change or reconcile.
Discord refuses past starts: an occurrence already started and never pushed is skipped.

Triggers: `events.event.v1` (subject only, debounced 5 s), enabling the guild event sync, authorization,
`resync` and the periodic reconcile.

## Account linking

`POST /me/link` stores a random `state` (SHA-256 only) and a PKCE verifier bound to the caller (10 min TTL)
and returns the Discord authorization URL (`scope=identify`, `code_challenge_method=S256`). Discord redirects
to the web page `/app/profile/discord/callback`, an authenticated page that posts `code` and `state` to
`POST /me/link/callback`: the state is consumed (single use, must belong to the caller), the code exchanged,
`GET /users/@me` read with the user token, and only the Discord user ID kept; the token is discarded. A Discord
account can be linked to one intranet account only (409).

## Background jobs

- **Gateway** (intents `GUILDS` + `GUILD_MEMBERS`, the latter privileged: enable *Server Members Intent* in
  the developer portal), held by one replica through the `discord-gateway` lease (30 s renewal).
- **Reconcile** (`discord-reconcile` lease, `DISCORD_RECONCILE_INTERVAL`): guild discovery, interrupted
  revocations, every member role (and the managed roles left in non-authorized guilds), every event.
- **Request-triggered jobs** (authorize, resync, mapping change, event sync enabled, account linked) run after
  the response and are coalesced per guild (or user): at most one runs and one waits, further requests are
  folded into the waiting one.
- Kafka consumer groups: `discord-events`, `discord-roles`, `discord-members` (the last one also runs when
  the integration is disabled, so that erasures drop the links).

## Data

MongoDB database `discord`:

| Collection | Content |
|---|---|
| `guilds` | `_id` (snowflake), `status` (`pending`, `authorized`, `revoking`), `event_sync`, `authorized_at`, `authorized_by`, `revoke_leave`. |
| `role_mappings` | `guild_id`, `intranet_role_id`, `discord_role_ids`, `updated_at`. |
| `managed_roles` | `guild_id`, `discord_user_id`, `discord_role_id`: roles added by the bot, the only ones it removes. |
| `links` | `_id` (Keycloak ID), `discord_user_id` (unique), `linked_at`. |
| `link_states` | `_id` (SHA-256 of the state), `user_id`, `verifier`, `created_at` (TTL 10 min). |
| `synced_events` | `guild_id`, `intranet_event_id`, `discord_event_id`, `starts_at`, `ends_at`, `hash`, `synced_at`. |
| `outbox`, `locks` | Audit relay, leases. |

Every write is audited (`discord.guild.join|leave|authorize|revoke|forget|update`, `discord.role_mapping.put|delete`,
`discord.member_role.add|remove`, `discord.event.create|update|delete`, `discord.link.create|delete`) with
ARNs and IDs only: `atl:discord:*:guild/<id>`, `atl:discord:*:guild/<id>/role-mapping/<roleID>`,
`atl:discord:*:link/<userID>`.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `HTTP_ADDR` / `METRICS_ADDR` | `:8098` / `:9198` | Listeners. |
| `MONGO_URI`, `MONGO_DATABASE` | `discord` | Store, outbox, leases. |
| `KAFKA_BROKERS` | | Consumers and audit relay. |
| `PRINCIPAL_PUBLIC_KEY`, `PRINCIPAL_SIGNING_KEY` | required | Verify callers; sign the `UserRoles` calls. |
| `AUTHZ_URL`, `EVENTS_URL` | `http://localhost:8081`, `http://localhost:8086` | Internal services. |
| `PUBLIC_WEB_URL` | `http://localhost:5173` | Public site, for the event links. |
| `DISCORD_APPLICATION_ID`, `DISCORD_CLIENT_SECRET` | required with a bot token | Application (OAuth2 client). |
| `DISCORD_BOT_TOKEN` | empty | Bot token; empty disables the integration (`/config` → `enabled: false`, other routes 503). |
| `DISCORD_REDIRECT_URL` | required with a bot token | `https://<web>/app/profile/discord/callback`, registered in the developer portal. |
| `DISCORD_SYNC_WINDOW` | `360h` | Event window (at most 62 days, the public API limit). |
| `DISCORD_RECONCILE_INTERVAL` | `15m` | Full reconcile period. |

## Local setup

The compose `apps` profile runs `discord` (disabled until `DISCORD_BOT_TOKEN` is set). To try it, create an
application in the [Discord developer portal](https://discord.com/developers/applications), enable the
*Server Members Intent*, add the redirect URL `http://localhost:3000/app/profile/discord/callback`, then
export `DISCORD_APPLICATION_ID`, `DISCORD_CLIENT_SECRET` and `DISCORD_BOT_TOKEN` before starting compose.
