# Homepage design

The **Graph paper** design is the production design of the whole site: public pages in `web/src/pages/` and
`web/src/features/site/`, member area through `.paper` (grain only, no grid).

Textures use repeated SVG grain/lines/dots, never gradients.

## Main page

It follows the visitor journey: who we are, what is on, "join", and the six poles. On
viewports at least 1024 x 640 it fits one screen; smaller ones scroll rather than clip content. Below
1024 px wide, the home page scrolls and the poles are their own screen (`?view=poles`).

- The poles are the planets of a gear train around the logo: the ring is fixed, the poles orbit and
  roll, labels stay upright. Picking one fills it in yellow and opens its sheet beside the train (`PoleSheet`: animated drawing from
  `PoleScene`, text, previous / next; below 1024px the poles are a still grid of tiles, which the sheet replaces until closed). Motion
  pauses on keyboard focus (phones have a button on the sheet), and is off with reduced motion. Replace drawings by
  filling `POLE_IMAGES` in `web/src/features/site/PoleSheet.tsx`.
- The running public event, otherwise the next one, sits under the introduction and leads to the agenda
  (on the agenda page, the same card opens the event details).
- No list of upcoming days: the full calendar is one step away in the navigation.
- Meaning of the marks: filled yellow button = join; yellow outline or dot = now or selected.
- Contact is a modal opened from the lower bar (`?modal=contact`).
- Each destination is linked once per page; the header lists only what the page does not offer.

Pole copy lives in `web/src/i18n/locales/site.fr.json` (English: `site.en.json`).

Recruitment CTAs open the `/recruitment` public page rather than a first-visit modal. Its copy lives in
`web/src/i18n/locales/recruitment.fr.json` and `recruitment.en.json`. It uses the public header and footer,
works without the backend and links to the public events page.

## Navigation

`PublicNav` offers the same destinations on every public page: Home, Workshops (`/?view=poles`),
Agenda and Join. From 1024px it is a top menu without Workshops, which the home page already shows;
below, a bottom tab bar. The current destination carries `aria-current="page"`.
