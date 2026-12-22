---
title: Access levels
description: Public, authenticated, permission, admin mode and step-up endpoints, with the elevated and sensitive permissions.
---

# Access levels

| Level | Who | Refusal |
|---|---|---|
| **Public** | Anyone, rate limited per IP | – |
| **Authenticated** | A signed-in user or an API key; some personal routes refuse keys | 401 `unauthenticated` |
| **Permission** | Holders of the permission on the resource, its project or its site | 403 `forbidden` |
| **Elevated** | The same, in admin mode (`X-Atl-Admin-Mode: 1`) | 403 `admin_mode_required` |
| **Sensitive** | The same, with a second factor validated less than 15 minutes ago; never an API key | 403 `step_up_required` |

The permission of each action is in the *Permissions* table of its [service page](../services/index.md). The flags
are declared in `pkg/catalog/permissions.go`.

## Public endpoints

| Path | Purpose |
|---|---|
| `GET /v1/auth/config`, `/v1/auth/login`, `/v1/auth/callback` | Login |
| `POST /v1/auth/dev-login` | Development only |
| `GET /v1/public/settings`, `/v1/public/settings/contact-email.svg` | Organization, sites, contact address as an image |
| `GET /v1/public/events`, `/v1/public/events/{id}` | Public events |
| `GET /v1/public/calendar.ics` | Public calendar |
| `GET /v1/public/calendar/{token}.ics` | Calendar of the owner of the token |

## Personal endpoints

These need no permission.

| Path | Purpose | API keys |
|---|---|---|
| `/v1/auth/me`, `/v1/authz/me/permissions` | Identity and permissions of the caller | yes |
| `/v1/auth/logout`, `/v1/auth/step-up/*` | Session and step-up | no |
| `/v1/authz/me/*` | Assignments, logins, API keys, second factors | no |
| `/v1/members/me` | Own profile | public profile of the owner only |
| `/v1/members/me/export`, `/v1/members/me/onboarding` | Data export, onboarding form | no |
| `/v1/events/me/calendar-token` | Calendar link | no |
| `/v1/discord/me/link` | Discord account | no |
| `/v1/notifications` | Inbox, preferences, own webhooks | no |
| `/v1/shortlinks` | Short links | no |

## Elevated permissions

| Permission | Gives |
|---|---|
| `authz.apikey.read`, `authz.apikey.revoke` | Every API key |
| `inventory.item.read_all` | Deleted items |
| `borrowing.sheet.read_all` | Every sheet, CSV export |
| `events.event.manage_all` | Every event, private ones included |
| `projects.project.read_all` | Every project |
| `finance.invoice.import`, `finance.payment.import` | Migration from another tool |

## Sensitive permissions

Step-up covers writes that destroy something or change privileges:

| Permission | Action |
|---|---|
| `authz.role.create`, `update`, `delete`, `assign` | Roles, grants and assignments |
| `members.member.create`, `delete`, `force_delete`, `export` | Accounts and export of personal data |
| `settings.organization.update`, `settings.site.manage` | Settings |
| `finance.account.manage` | Bank connections |
| `discord.guild.authorize` | Discord servers |

**One read needs it too**: the identity data and ID photo of a borrower (`borrowing.identity.read`). The rule is in
the borrowing service, not in the catalogue. Adding or removing a second factor also needs a step-up once the user
has one.
