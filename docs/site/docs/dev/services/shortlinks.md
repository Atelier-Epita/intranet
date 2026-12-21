---
title: shortlinks
description: Short share links (<web>/s/<id>) to intranet pages, created by the top-bar share button.
---

# shortlinks

**Role**: stores short links that point to an intranet page and its state (path, query, fragment). The web
top bar has a share button that shortens the current page and copies `https://<web>/s/<id>` to the
clipboard. Opening the link goes through the usual login flow, then lands on the shared page.

**Limits**: user sessions only (API keys and services get 403), no catalogue permission. A link grants
nothing: the target page checks access as usual. Only `/app…` paths are accepted, never another origin or
another short link.

Decision record: `docs/specs/decisions/2026-12-21-short-links.md`.

```mermaid
sequenceDiagram
  participant U as browser
  participant W as web
  participant S as shortlinks
  U->>S: POST /v1/shortlinks {path: "/app/search?q=dupont"}
  S-->>U: {id: "aZ3_k9", url: "https://<web>/s/aZ3_k9"} (copied to the clipboard)
  U->>W: /s/aZ3_k9
  W-->>U: redirect /app/s/aZ3_k9 (login first if needed)
  U->>S: GET /v1/shortlinks/aZ3_k9
  S-->>U: {path: "/app/search?q=dupont"}
  U->>W: replace URL with the path
```

## API

| Route | Purpose |
|---|---|
| `POST /v1/shortlinks` | Body `{"path": "/app/..."}`. Returns the link (`id`, `path`, `url`, `created_at`, `expires_at`). A live link to the same path is reused and renewed. `422` for a path outside the intranet. |
| `GET /v1/shortlinks/{id}` | Resolves a live link; `404` (`link_not_found`) when unknown or expired. |

## IDs

Random URL-safe base64 (`A–Z a–z 0–9 - _`, no padding), `SHORTLINKS_MIN_LENGTH` characters (6). The ID is
the MongoDB `_id`. On a collision another ID is drawn, and after 4 collisions at one length the length
grows by one, up to 22 characters. An insert replaces an expired document under the same ID, so expired
IDs become free right away, before the TTL index purges them.

## Data

Collection `links`: `_id`, `path`, `path_hash` (SHA-256, reuse lookup index), `created_at`, `expires_at` (TTL
index). No creator, no names. Audit records `shortlinks.link.create` / `shortlinks.link.renew` carry
the ARN `atl:shortlinks:*:link/<id>` only.

## Environment

| Variable | Default | Purpose |
|---|---|---|
| `HTTP_ADDR` | `:8099` | HTTP listener |
| `METRICS_ADDR` | `:9199` | Metrics listener |
| `MONGO_URI` / `MONGO_DATABASE` | local / `shortlinks` | Database |
| `KAFKA_BROKERS` | `localhost:19092` | Audit outbox relay |
| `PRINCIPAL_PUBLIC_KEY` | required | Verifies the gateway principal token |
| `PUBLIC_WEB_URL` | `http://localhost:3000` | Origin of the shareable URL |
| `SHORTLINKS_TTL` | `4320h` (180 days) | Link lifetime, renewed on each share |
| `SHORTLINKS_MIN_LENGTH` | `6` | Length of a new ID (4–22) |
