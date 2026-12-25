# Frontend guidelines

## Stack

- React 19.3, TypeScript 7
- TanStack Start (selective SSR) + TanStack Router + TanStack Query
  - Public pages (main page, public events, legal pages): server-side rendered, cached, fast.
  - Private pages: client-rendered (`ssr: false`), split by route.
  - The Node render server holds no business logic; all data comes from the API.
  - It is one more proxy for the gateway: its API calls carry `X-Forwarded-For` with the chain received, unchanged,
    then the address of its peer. The gateway decides what it trusts (`TRUSTED_PROXIES`).
  - A page rendered without its data (429, 5xx, timeout) is sent with `no-store`, never the public cache policy.
- Untitled UI React open-source components (MIT) on React Aria Components + Tailwind CSS v4: prefer an existing
  component over a hand-made one. Brand tokens (yellow #fab60a, dark blue #222838, Atkinson Hyperlegible) in the
  Tailwind theme.
- Schedule-X for the events calendar (month / week / day / list).
  - Shared by public planning and private planning. The landing page only shows the current or next public event.
  - Timed views cover 00:00–24:00 in a compact grid, using page scrolling instead of an internal vertical scrollbar.
  - Public pages keep server-rendered event content while the interactive calendar loads.
- i18next / react-i18next (French default, English)
- Biome (lint/format), Vitest (unit), Playwright (e2e)

## Layout and interaction

- Modern design with rounded components (cards, inputs, buttons, modals); the **sidebar keeps rectangular items**.
- Fully responsive, no overlapping elements at any width from 360 px phones to wide screens.
- Everything scales with the screen: sizes are in `rem` and the root size is fluid (`styles/global.css`: 100% up to
  1440x900, 125% at 2560x1440). No page, top bar or lower bar has a maximum width; only running text keeps a readable measure.
- Content of the member area follows the room it has, not the screen: `main`, the windows and the tables are
  containers, so use `@md:` / `@2xl:` variants there. `sm:` / `lg:` are for the shell and the phone layout.
- The sidebar and the windows (except the small confirmations) are resized from their right edge with `ResizeHandle`:
  pointer, arrows, Home / End; double click or Enter restores the default. Widths are kept in `rem` per device
  (`useStoredWidth`). A narrow sidebar folds to its icons.
- Hovering Finances, Ventes or Administration in the sidebar opens a panel with the sections the user may open
  (`submenuOf`); the right arrow opens it from the keyboard, Escape or the left arrow closes it. The tabs of the pages
  remain: touch screens and the phone menu have no panel.
- Member area below `lg` is built for one hand: a bottom bar (home, two modules, QR reader, menu),
  panels rising from the bottom, list filters folded, and the actions of a panel pinned under the thumb.
- Module list pages are the only full pages; details, create / edit forms and confirmations open in
  **centred modals**, never side panels, whose state lives in the URL (search params) so they can be linked and closed with Back.
- Clicking the backdrop dismisses modals, including forms; Escape and close buttons also dismiss them.
- A task made of several steps stays in one window until it is done; it never closes to continue elsewhere.
- A **Tableau de bord** (`/app`) aggregates what matters for the user across modules (permission-aware widgets).

## Browser security

- Every page has a content security policy (`src/ssr/csp.ts`). `script-src` is `'self'` plus the SHA-256 of the inline
  scripts of that page, never `'unsafe-inline'`. The renderer marks its scripts with a nonce; the server hashes the
  marked ones, then removes the nonce. The page and its policy are cached together, and an injected script gets no hash.
- A new external host called by the browser must be added to the policy, and to the privacy page if it receives
  personal data.
- `S3_PUBLIC_ENDPOINT` and `DOCUMENSO_PUBLIC_URL` limit the hosts of pictures and of the signing frame. `Permissions-Policy`
  leaves only the camera, for the site itself.
- Logout: when the server confirms, the data kept in the tab is removed and the browser follows `end_session_url`
  (HTTPS, or HTTP on the same host in development). When it does not, the user is told and stays signed in on screen.
- Drafts in `sessionStorage` are bound to the user and expire (2 h for a loan). Another user opening the tab clears them.
- Profile pictures come from our own files, or are initials; never from the login provider.

## General rules

- Do not bloat the frontend
- Every page fully translated between french and english (french is the main language)
- Loading is asynchronous, the page must not wait for every resource before displaying
- Text equivalent for every image (WCAG 2.2 AA target)
- Use pagination
- Selection pickers offer an initial page on focus without requiring text. Inventory suggestions
  use recent borrowing/consumption activity, retain site and permission filters, and remain searchable.
- Hide every button / action the user has no permission to use
- Supported browsers: Chrome, Edge, Firefox, Brave (desktop and mobile)
- Camera integration for borrowing photos and QR scanning (`getUserMedia` / file input with `capture`); photos are taken in a full-screen camera
- The QR button of the bottom bar starts the reader at once, with the creation shortcuts below it. It opens what a
  label identifies (`A-` item, `L-` location, `P-` production item) and the pages and short links of the same site;
  any other QR code is refused, never followed. A code found freezes the picture and is outlined; the user opens it, or
  presses the picture to scan again.
- QR codes are decoded on the device: Barcode Detection API when it works, else `jsqr`, loaded on demand. The live
  camera needs HTTPS (or localhost); without it, a photo of the label is read instead, and the code can be typed.

## Trees

`components/tree` shows every hierarchy that can be collapsed or rearranged. Do not write another one.

- `TreeView` works with the mouse, touch and the keyboard: arrows, typing a name, expand all, collapse all. Branches may
  load their content when opened. Without `moves`, it is read-only.
- Rows move by drag and drop, or with "Move to…", which picks the destination from lists.
- Moves stay local (`useTreeMoves`). `TreeSaveBar` appears at the bottom only when something moved, with Save and
  Cancel; everything is saved in one request, and a refused save keeps the moves.
- Leaving the page with unsaved moves asks for a confirmation.

`features/lines` holds the lines of orders, quotes and invoices, built on this tree: `LinesLayout` shows the tree beside
the editor of the picked line (above it on narrow screens), `LinesView` is read-only. `OptionGroups` and
`PersonalizationInputs` edit a line. Here moves change the form at once and are saved with it, without a save bar.

## Projects

- **Window** (`?panel=project&id=…&tab=…`): the overview, the `modules` of the project in their order, then members and
  API keys. It opens on `default_module`. A module the user may not read stays hidden.
- **Creation**: a first step offers the presets with the default one selected, skipped when there is only one. The
  modules are changed afterwards, in the edition form.
- **Presets**: managed in a window opened from the project list (`?modal=project-presets`).
- **Production** (`features/projects/production`): progress, the tree of lines, units and options, order tasks, workload
  and activity. Items are read when their branch opens. A bar acts on the selected items; an item opens in its own
  window, over the project. Labels go to a label printer or are printed by the browser.

## Linked resources

- Any field referencing another resource (customer, project, member, item, product, supplier…) uses a
  search-as-you-type picker (`AsyncPicker`), never a raw ID input. Document lines (quotes, invoices) offer
  a catalogue product picker that prefills description, unit, price and VAT.
- Every displayed reference is a `ResourceLink` (or wrapped in `ResourceHover`) from `features/hovercard`.
  Hovering or focusing it for 500 ms opens a short card (title, status, at most three facts). One registry
  entry per resource kind (`registry.ts`: loader + router target); API modules load on first hover.
  Adding a kind = one registry entry, one `HOVER_KINDS` value and `hovercard.*` strings.

## Admin mode

Admin accounts are used as normal user accounts, like GitLab admin mode.

- Without admin mode, lists show the user's own scope (e.g. their projects, not hundreds of projects).
- Admin mode is a toggle that enables *elevated* permissions (still enforced by Permify): it shows resources the user has no
  reason to see in normal use (e.g. projects that do not belong to them).
- Admin menus (member management, finance, ...) are separate menus and never need the toggle.

## Theme

- Light theme by default, dark theme option.
- Language and theme follow the member's account (`locale` and `theme` of the members service); cookies keep a copy so
  that the server renders the right page at once. The account wins when a visit starts, unless the member changed the
  preference in this browser since the last sync. Changes made elsewhere show at the next visit. Sidebar and window
  widths depend on the screen and stay in the browser.
- Every page sits on drawing paper (`.paper`, `styles/paper.css`): a flat paper colour with a repeated SVG grain.
  Public pages add the drafting grid (`data-grid`); the member area keeps the grain without the grid.
  Textures are static tiles, never gradients. Paper, rules and ink are the `paper`, `paper-soft`, `paper-line`,
  `ink` and `ink-muted` theme colours, with a dark counterpart.
- Public pages follow the "graph paper" kit direction: ruled sections, square tickets and sheets, poles floating
  around the logo (`features/site/PoleOrbit`, still with reduced motion) and the yellow kept for actions and marks.
- Blue, teal and violet accents distinguish event types and dashboard widgets; yellow remains the main brand accent.
- Compatible with extensions like Dark Reader (no hard-coded colors in images, use `color-scheme`, tokens only).

## Image management

Expect low to medium traffic; preloading pages or images is acceptable, but never load thousands of images for a single page.

- Images come directly from S3 through short-lived presigned URLs (applies to most S3 data).
- Images are served as webp or svg. Uploads are converted server-side (including HEIC from phones), EXIF stripped.
- User-uploaded SVG is sanitised.

## Search bar

- Main search bar (top): fuzzy search through every resource the user has access to, results menu under the bar.
- Narrowed search bar: filters/sorts the list under it, no menu.
- Search as you type: 300 ms debounce, minimum 2 characters, in-flight requests cancelled (AbortController),
  server-side rate limit per user.

## Lists

- The search, the filters, the tab and the order of a list page live in the URL (`lib/useUrlFilters.ts`), so that a
  reload, Back or a shared link brings the same list back. Default values are left out of the URL.
  Exception: the search of the external borrowers, whose names are encrypted at rest.
- Clicking a column header sorts the whole list on the server, ascending then descending (`sort=name`, `sort=-date`).
  A column is `sortable` when the API lists its `id` as a `sort` value.
- Default order: by name for members, items, products, promotions, budgets and devices; most recent first elsewhere.
  Draft invoices, which have no date yet, come before the issued ones.
- Names encrypted at rest (customers, suppliers, external borrowers) cannot be sorted by the database.

## Frontend style

- Visual identity of the association [HERE](./style/visual_identity.md)
- Reuse `BrandShape` / `BrandDecoration` for the association's angular linework. Keep yellow
  restrained with low-opacity strokes; decorations must not block interaction or obscure text.
- Accompany navigation and category labels with meaningful icons; language flags supplement visible language names.

## Inputs

- Use the correct input types, especially for security (passwords, secrets, API keys shown once),
  hide sensitive fields behind a spoiler box.
- Automatically interpret input files and convert them when needed (e.g. images).
- CSV import forms show an info bubble describing the expected format.
- Creation forms default their site to the first configured site attached to the current member
  (or the sole site when no profile site is available). Existing values and manual choices take precedence.
- New events are public by default. Choosing a start suggests an end one hour later (same day for
  all-day events); changing the start updates an automatic end and repairs an end before the start,
  while retaining a valid custom end. Calendar-slot prefill and time zones are respected.
- Borrowing starts at creation/checkout; its initial due date is tomorrow at the same local time.
- Address fields suggest French postal addresses directly from the anonymous IGN Géoplateforme completion
  API (`type=StreetAddress`, five suggestions). Organization/host and site fields use the full address;
  customer/supplier selection fills street (including house number), postal code, city and FR, preserving
  the address complement. Manual and multiline entry remain available; non-French parties keep manual entry.
- Customer/supplier lookups use a complete five-digit postal code as IGN's `zipcode` filter; otherwise
  the city is appended to the search text. A complete postal code takes precedence over a stale city.
  Locality changes refresh the active street lookup, cancel obsolete requests and use separate cache entries.
- Lookups start after three characters and 400 ms of inactivity in an edited, focused field. Requests
  share a serial queue (at most one per second) and a bounded five-minute in-memory cache. No SSR calls.
  Readable `Retry-After` and quota/reset headers govern cooldowns; 429 without exposed headers waits at
  least five seconds. Errors/timeouts retry silently with exponential backoff up to one minute, only while
  the latest query remains active. Blur, hidden pages, edits and unmount cancel work. The provider currently
  does not expose quota headers through CORS, so conservative fallback timing is necessary.
  `VITE_ADDRESS_COMPLETION_URL` overrides the public endpoint at build time.

## Notifications

- In-app notification center. No browser push; refusing browser notifications must not cause any issue.

## Lower bar

The lower bar contains standard legal information (mentions légales, privacy policy, contact) built from settings.
Public contact addresses are rendered as server-generated SVG outlines, with spoken FR/EN alternatives.
Do not include plain addresses in public page data, image metadata or `mailto:` links.
The privacy page names the recipients, cookies, legal bases and retention periods. Update it when one of them changes.
