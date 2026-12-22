# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary: volunteer members (bénévoles) of L'Atelier, the EPITA student association that runs the makerspace
(FabLab) on two campuses (Kremlin-Bicêtre near Paris, Strasbourg). They use the intranet in the workshop, often one-handed
on a phone or at a shared workstation, to borrow tools, book machines and rooms, log consumables, follow projects and
create events. The association has no employees, only volunteers, with 50 to 2,000+ members and 30 to 500 daily active users.

Secondary (confirmed by specs, not by interview): administrators (bureau, trésorier, lab managers) handling members,
finance and permissions; anonymous public visitors reading the landing page and public events.

## Product Purpose

An intranet that serves as the association's ERP: inventory of tools and consumables (100,000+ items), borrowing sheets,
events and reservations, projects, members and trainings, finance and bank sync, devices, sales, search and
notifications. It exists to reduce loss of items and to manage everything, especially administration, in one place on tight finances.
Success: fewer lost tools, borrowings recorded in the app instead of on paper, a single source of truth across sites.

## Positioning

Makerspace-native and project-centred: tool borrowing, QR-labelled inventory, indicative trainings, projects as the hub
that ties events, inventory, purchasing and finance together, per-site scoping, IAM-style permissions, French-first,
and affordable for a tight-budget student association. Generic ERPs and workspaces do not model this.

## Operating Context

- Poles are labels, not permission scopes: Tech, Vélo, Textile, Mécanique, 3D printing, Communication.
- Physical places are a customisable inventory location tree (site, room, furniture, shelf, bin).
- Identity: Google Workspace for non-profits plus Keycloak (login through Google). Self-hosted servers.
- Public hostnames: atelier-maker.fr and lemaker.fr (site), api., auth., docs., mcp. (MCP for AI assistants).
- Devices talk only to the HTTP API. QR labels and camera capture (borrowing photos, scanning) are part of daily work.
- Admin accounts act as normal users; an admin-mode toggle elevates permissions.

## Capabilities and Constraints

- Backend Go services; frontend React 19 + TypeScript, TanStack Start/Router/Query, Untitled UI React (React Aria + Tailwind v4), Schedule-X, i18next. Details in `docs/specs/frontend.md`.
- Public pages are server-side rendered and cached; private pages are client-rendered.
- Every list paginated; every write audited; actions the user cannot perform are hidden; deny by default.
- UI and seeded data in French with English translation; code, URLs and API values in English.
- Browsers: Chrome, Edge, Firefox, Brave (desktop and mobile).
- Module list pages are the only full pages; details, forms and confirmations open in URL-driven centred modals, never side panels.
- Light theme by default with dark option; a Tableau de bord at `/app` shows permission-aware widgets.
- Do not bloat the frontend; prefer existing Untitled UI components over hand-made ones.

## Brand Commitments

Yellow #fab60a (actions and marks, kept restrained), dark blue #222838, Atkinson Hyperlegible, the angular `BrandShape` /
`BrandDecoration` linework, and the "graph paper" / drawing-paper direction (paper, grain, drafting grid on public pages).
Rounded components, with rectangular sidebar items. Source of truth: `docs/specs/style/visual_identity.md` and `docs/specs/frontend.md`.

## Evidence on Hand

Specs in `docs/specs/`, an existing frontend in `web/` (an earlier version was judged immature: overlaps, too many
pages, hand-made UI), and French seeded data. No testimonials or usage metrics are recorded; do not fabricate any.

## Product Principles

1. Fast at the workbench: common tasks (borrow, return, scan, log) take few taps and work one-handed at 360 px.
2. Project-centred: surface the project and its context rather than isolated records.
3. Honest permissions: show only what the user may do, and never lock safety behind software (trainings are indicative).
4. French first, fully translated, plainly worded for students and volunteers.
5. Light and lean: no overlap, no bloat, asynchronous loading, ready-made components.

## Accessibility & Inclusion

WCAG 2.2 AA target: text equivalents for images, keyboard operation, reduced-motion respected, tokens only so extensions like
Dark Reader work. Taken from `docs/specs/frontend.md`; not discussed in the interview.
