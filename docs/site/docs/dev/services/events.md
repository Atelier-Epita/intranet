---
title: events
description: Calendar events, visibility, recurrence, public and personal feeds, Google Calendar.
---

# events

The calendar of the association: events and machine bookings, public or private. It serves the public agenda, ICS
feeds and pushes public events to Google Calendar. There is no approval, no registration and no conflict detection,
and booking a machine does not change its status.

OpenAPI: [events](/dev/api/events).

## Permissions

| Action | Rule |
|---|---|
| Public events and calendar | Anyone |
| Create | `events.event.create` |
| Update, delete | Creator, or `events.event.update`, `events.event.delete`, or `events.event.manage_all` (elevated) |
| Move to another site or project | Also `events.event.create` there |
| Read a private event | See below |
| Personal calendar link, own invitations by name (`/v1/events/me/*`) | Signed-in user |
| Google resynchronisation | `events.calendar.manage` |

`events.event.read` only shows the menu in the web app; the service never checks it.

## Visibility

A private event is fully visible to:

- its creator and the people who may update it;
- the invited users, and the members of the invited roles;
- the holders of `events.event.read_private`, when `invite_read_private_holders` is set.

For anyone else it does not exist (404), or, with `show_as_busy`, it is a busy slot: title "Réservé", time, site,
location and items only. The rule is the same in lists, feeds and the public API.

## Model

| Field | Rule |
|---|---|
| Dates | One occurrence lasts 92 days at most; `timezone` defaults to `DEFAULT_TIMEZONE` |
| `recurrence` | RFC 5545 `rrule`, once a day at most, `COUNT` up to 10000, up to 500 exceptions |
| `invitees` | 500 users, 50 global roles, 50 project roles |
| `item_ids` | Up to 50. Items, project and site are not checked against their services |
| `version` | Optional on a write (body, `If-Match` or `?version=`): 409 `version_conflict` when it is old |

Expanding a series starts near the requested period, whatever its age, and stops after 10000 occurrences.

A period covers 62 days at most in the public API, 366 for a signed-in user.

## Feeds

| Feed | Content |
|---|---|
| `/v1/public/calendar.ics` | Public events and busy slots, 31 days back and 12 months ahead |
| `/v1/public/calendar/{token}.ics` | What the owner of the token may read, without admin mode |

A user has one token, shown once and stored hashed; traces and logs hold the route, never the token. It is suspended while the member is deleted, works again if they
are restored, and is removed on erasure.

## Google Calendar

A consumer pushes public events and removes the others; a job reconciles everything every
`GOOGLE_RECONCILE_INTERVAL`. Busy slots are never sent. Without credentials a fake calendar is used, except in
production.

## Events and audit

| Topic | Content |
|---|---|
| out `events.event.v1` | `created`, `updated`, `deleted` |
| out `audit.records.v1` | `events.event.*`, `events.calendar_token.*`, `events.google.*` |
| in `events.event.v1` | Google Calendar |
| in `members.member.v1` | `deleted`, `restored`, `erased`: calendar token; invitations on erasure |

## Data

Database `events`: `calendar_events` (state), `calendar_tokens`, `google_events` (mapping), `events` (log),
`outbox`, `locks`. The job `events-purge` removes deleted events after `EVENT_PURGE_DELAY`; the log is kept.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Asks authz what the owner of a personal feed may read |
| `EVENTS_PUBLIC_URL` | `http://localhost:8080` | API address in the feed links |
| `EVENTS_CALENDAR_NAME` | `Atelier` | Name of the calendars |
| `DEFAULT_TIMEZONE` | `Europe/Paris` | Time zone |
| `EVENT_PURGE_DELAY`, `EVENT_PURGE_INTERVAL` | `720h`, `1h` | Purge |
| `GOOGLE_SA_JSON_FILE`, `GOOGLE_CALENDAR_ID` | empty | Service account and calendar; required in production |
| `GOOGLE_RECONCILE_INTERVAL` | `30m` | Reconciliation |
