---
title: shortlinks
description: Short share links to intranet pages.
---

# shortlinks

The share button of the web app turns the current page into `<web>/s/<id>`. Opening the link asks for a login if
needed, then shows the page with its filters.

OpenAPI: [shortlinks](/dev/api/shortlinks). Decision: `docs/specs/decisions/2026-12-21-short-links.md`.

## Rules

- User sessions only; no permission. A link gives no right: the page checks access as usual.
- Only `/app…` paths are accepted (422 otherwise).
- Sharing the same page again returns the same link and renews it.
- IDs are random, `SHORTLINKS_MIN_LENGTH` characters, longer after 4 collisions. An expired ID can be used again.
- Creations and renewals are audited. The creator is not stored with the link: only the audit records tell who shared a page.

## Data

Database `shortlinks`: `links`, `outbox`, `locks`. MongoDB deletes the expired links.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PUBLIC_WEB_URL` | `http://localhost:3000` | Start of the link |
| `SHORTLINKS_TTL` | `4320h` | Lifetime |
| `SHORTLINKS_MIN_LENGTH` | `6` | 4 to 22 |
