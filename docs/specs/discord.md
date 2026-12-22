# Discord

One bot per deployment connects the intranet to the Discord servers of the association. Reference:
[service page](../site/docs/dev/services/discord.md). Reasons:
[decision](./decisions/2026-12-20-discord.md).

- A server does nothing until an admin authorizes it, with a step-up.
- The intranet is the source of truth: roles and events go from the intranet to Discord, never back.
- The bot only removes the roles it gave. It never gives a role with administration or moderation permissions.
- Only public events are published.
- Members link their account themselves. Only the Discord ID is stored.
- Public pages have link previews (OpenGraph, `theme-color`), including `/events/{id}`.

Screens: `/app/admin/discord` (servers, settings, role mappings, channels, members, events), and "Linked accounts" in
the profile, with the return page `/app/profile/discord/callback`.
