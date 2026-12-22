# Public pages

The **graph paper** design covers the whole site: public pages in `web/src/pages/` and `web/src/features/site/`, and
the member area through `.paper` (grain only, no grid). Textures are repeated SVG tiles, never gradients.

## Home page

- From 1024 × 640 it fits one screen. Smaller screens scroll, and the poles have their own screen (`?view=poles`).
- The poles turn around the logo like gears. Picking one opens its sheet (`PoleSheet`); below 1024 px they are a grid.
  Motion pauses on keyboard focus and is off with reduced motion. To replace a drawing, fill `POLE_IMAGES` in
  `web/src/features/site/PoleSheet.tsx`.
- The current public event, or the next one, is under the introduction. The full calendar is in the agenda.
- A filled yellow button means "join"; a yellow outline or dot means now or selected.
- Contact is a modal (`?modal=contact`). Each destination is linked once per page.
- "Join" opens `/recruitment`, which works without the backend.

Texts are in `web/src/i18n/locales/`: `site.fr.json`, `recruitment.fr.json` and their `en` versions.

## Navigation

`PublicNav` offers Home, Workshops (`/?view=poles`), Agenda and Join on every public page: a top menu from 1024 px
(without Workshops), a bottom bar below. The current page has `aria-current="page"`.
