# Short share links (2026-12-21)

Answered design questions for the share button and its short links (`https://<web>/s/<id>`).

| Question | Decision |
|---|---|
| Service | New Go service `shortlinks` (MongoDB `shortlinks`, port 8099). None of the existing services owns this concern. |
| What is shared | The current intranet page: path, query and fragment. Every resource page keeps its state in the URL (search terms, filters, open panel), so one generic button covers members, events, searches, etc. |
| Accepted targets | Intranet paths only (`^/app(/\|?\|#\|$)`, same as the post-login redirect), at most 2048 characters. No scheme, host, `//`, backslash or control character, and never another short link. The web app checks the path again (`safeRedirect`) before navigating. A link cannot become an open redirect. |
| ID format | Random URL-safe base64 (RFC 4648 §5, no padding) from `crypto/rand`. No counter or hash, so IDs reveal neither the order nor the target. |
| Length / collisions | 6 characters by default (36 bits, `SHORTLINKS_MIN_LENGTH`, 4–22). The ID is the document `_id`: a duplicate key draws again. After 4 collisions at one length, the length grows by one character. An expired ID that the TTL index has not purged yet counts as free and is taken over. |
| Lifetime | 180 days (`SHORTLINKS_TTL`), enforced on read (`expires_at > now`). A MongoDB TTL index purges expired links. Sharing the same path again returns the same live link and renews it for another 180 days, so the same page keeps one short URL. |
| Authentication | `/s/<id>` redirects to `/app/s/<id>` and goes through the normal session check and login flow, then resolves the link and replaces the URL with the target page. |
| Permissions | No catalogue permission: like Discord account linking, any **user session** may create and open links. API keys and services get 403. A link grants nothing, because the target page runs its own permission checks. |
| Enumeration | 6 random characters give ~68 billion IDs, and the gateway allows 1,200 requests a minute per user, so walking the ID space is impractical. Only user sessions may resolve. |
| Audit / privacy | `shortlinks.link.create` and `shortlinks.link.renew` are audited with the link ARN (`atl:shortlinks:*:link/<id>`) and no path. The creator is not stored on the link: links are shared between users who share the same page. |
| UI | One discreet icon button (share icon) in the top bar, next to the notifications. One click creates the link, copies it to the clipboard and confirms with a toast that shows the URL. If the clipboard is refused, a toast shows the URL to copy by hand. The windows of single records, which cover the top bar, have the same button in their header. |
