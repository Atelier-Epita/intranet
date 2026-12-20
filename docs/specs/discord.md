# Discord

Design decisions: [decisions/2026-12-20-discord.md](./decisions/2026-12-20-discord.md).

## Configuration (env)

| Variable | Default | Meaning |
|---|---|---|
| `DISCORD_APPLICATION_ID` | — | Application (client) ID. |
| `DISCORD_CLIENT_SECRET` | — | OAuth2 client secret (account linking). |
| `DISCORD_BOT_TOKEN` | — | Bot token. Empty: the integration is disabled (`/config` reports `enabled: false`, other routes 503). |
| `DISCORD_REDIRECT_URL` | — | Account linking redirect, the web page `/app/profile/discord/callback`. |
| `PUBLIC_WEB_URL` | — | Public site base URL, for event links in Discord descriptions. |
| `EVENTS_URL`, `AUTHZ_URL` | — | Internal service URLs. |
| `DISCORD_SYNC_WINDOW` | `360h` | Events pushed when their next occurrence starts within this window. |
| `DISCORD_RECONCILE_INTERVAL` | `15m` | Full role + event reconcile period (under a lease). |

Ports: HTTP `:8098`, metrics `:9198` (compose and Helm override `METRICS_ADDR` to the shared `:9090`).

## Permissions

| Name | Scope | Sensitive | Checked on |
|---|---|---|---|
| `discord.guild.authorize` | global | yes | `atl:discord:*:guild/<guildID>` (authorize, revoke); `atl:discord:*:guild/*` (see pending guilds) |
| `discord.guild.read` | global | no | `atl:discord:*:guild/<guildID>`; lists filtered with `Lookup` |
| `discord.guild.update` | global | no | `atl:discord:*:guild/<guildID>` (settings, role mappings, resync) |

Linking one's own account only needs an authenticated user principal (not an API key).

## REST API (`/v1/discord`, authenticated)

Lists use cursor pagination (`cursor`, `limit`; response `{items, next_cursor}`). Errors are problem+json.

| Method & path | Permission | Body → response |
|---|---|---|
| `GET /config` | authenticated | → `{enabled, application_id, install_url}` (`install_url` empty without `authorize` on `guild/*`) |
| `GET /guilds?status=authorized\|pending` | read (filtered) / authorize for `pending` | → page of `Guild` |
| `GET /guilds/{guild}` | read | → `Guild` |
| `POST /guilds/{guild}/authorize` | authorize | → `Guild` (guild must be pending, i.e. the bot is a member) |
| `POST /guilds/{guild}/revoke` | authorize | `{leave: bool}` → 204. Marks the guild `revoking` (hidden, nothing new done there), removes managed roles and synced Discord events, then forgets it. Retried by a new call or the periodic reconcile when interrupted. |
| `PATCH /guilds/{guild}` | update | `{event_sync?: bool}` → `Guild` |
| `POST /guilds/{guild}/resync` | update | → 202 |
| `GET /guilds/{guild}/channels` | read | → page of `Channel` |
| `GET /guilds/{guild}/roles` | read | → page of `Role` |
| `GET /guilds/{guild}/members?query=` | read | → page of `Member` (live from Discord, never stored) |
| `GET /guilds/{guild}/role-mappings` | read | → page of `RoleMapping` |
| `PUT /guilds/{guild}/role-mappings/{intranetRoleID}` | update | `{discord_role_ids: [..]}` → `RoleMapping` (422 `not_assignable` if a role is not assignable, privileged roles included) |
| `DELETE /guilds/{guild}/role-mappings/{intranetRoleID}` | update | → 204 |
| `GET /guilds/{guild}/events` | read | → page of `SyncedEvent` |
| `GET /me/link` | user | → `Link` |
| `POST /me/link` | user | → `{authorize_url}` (state + PKCE verifier kept server-side, 10 min, single use) |
| `POST /me/link/callback` | user | `{code, state}` → `Link` (state must belong to the caller) |
| `DELETE /me/link` | user | → 204 |

Shapes:

```
Guild        {id, name, icon_url, status: authorized|pending, event_sync, authorized_at?, bot_top_role_position}
Channel      {id, name, type: text|voice|category|announcement|stage|forum|other, parent_id, position}
Role         {id, name, color, position, managed, privileged, assignable}
Member       {user_id, username, display_name, avatar_url, role_ids, bot, linked}
RoleMapping  {intranet_role_id, discord_role_ids, updated_at}
SyncedEvent  {intranet_event_id, discord_event_id, starts_at, ends_at, synced_at}
Link         {linked, discord_user_id?, username?, avatar_url?, linked_at?}   // username/avatar looked up live
```

A role is **privileged** when it carries `ADMINISTRATOR`, `MANAGE_GUILD`, `MANAGE_ROLES`, `MANAGE_CHANNELS`,
`MANAGE_WEBHOOKS`, `MANAGE_GUILD_EXPRESSIONS`, `MANAGE_EVENTS`, `MANAGE_THREADS`, `MANAGE_NICKNAMES`,
`BAN_MEMBERS`, `KICK_MEMBERS`, `MODERATE_MEMBERS`, `MENTION_EVERYONE`, `MANAGE_MESSAGES` or `VIEW_AUDIT_LOG`.
A privileged role is never assignable (a `discord.guild.update` holder must not hand out moderation rights
through a mapping); a mapped role that becomes privileged is no longer assigned and the bot's grants of it are
removed at the next reconcile.

## Internal dependencies

- `authz` RPC `UserRoles(principal_token, user_ids[]) → [{user_id, role_ids[]}]`: global role IDs, default role
  included. The `discord` service principal only. Client: `authzclient.UserRoles(ctx, userIDs)`.
- `events` public API: `GET /v1/public/events?from&to` (filter out `busy`) and new
  `GET /v1/public/events/{id}` (404 unless public and not deleted) → `{id, title, description, site_id, location,
  all_day, external_guests_allowed, recurring, next: {starts_at, ends_at}?}`.
- Kafka consumed: `events.event.v1` (subject only → debounced event reconcile), `authz.assignment.v1` (user
  reconcile), `authz.role.v1` (full role reconcile), `members.member.v1` (`deleted`, `erased` → unlink).

## Web

- Admin tab `discord` (`/app/admin/discord`): guild list (authorized + pending), install link, guild detail with
  tabs *Settings*, *Role mappings*, *Channels*, *Members*, *Events*. Authorize / revoke go through step-up.
- Profile: "Linked accounts" card with Discord link / unlink; callback page `/app/profile/discord/callback`.
- Link previews: OpenGraph + `theme-color` on public pages, public event page `/events/{id}`.
