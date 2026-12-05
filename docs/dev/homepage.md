# Homepage design

The **Graph paper** design is the production design of the whole site: public pages in `web/src/pages/` and
`web/src/features/site/`, member area through `.paper` (grain only, no grid).

Textures use repeated SVG grain/lines/dots, never gradients.

## Main page

It follows the visitor journey: who we are and "join", the six poles, then the next sessions. On
viewports at least 1024 x 640 it fits one screen; smaller ones scroll rather than clip content. Below
1024 px wide, three views (discover, poles, agenda) replace the single screen.

- The poles are the planets of a gear train around the logo: the ring is fixed, the poles orbit and
  roll, labels stay upright. Picking one fills it in yellow and opens its sheet beside the train (`PoleSheet`: animated drawing from
  `PoleScene`, text, previous / next; below 1024px the poles are a still grid of tiles, which the sheet replaces until closed). Motion
  pauses on hover, focus or with its button, and is off with reduced motion. Replace drawings by
  filling `POLE_IMAGES` in `web/src/features/site/PoleSheet.tsx`.
- The running public event, otherwise the next one, sits under the introduction.
- The timeline shows five days of public events; a day with more opens them in a modal. The full
  calendar is reached from the header.
- Meaning of the marks: filled yellow button = join; yellow outline or dot = now or selected;
  ink dot = a day with events; empty dot = none.
- Contact is a modal opened from the lower bar (`?modal=contact`).
- Each destination is linked once per page; the header lists only what the page does not offer.

Pole copy lives in `web/src/i18n/locales/site.fr.json` (English: `site.en.json`).

Recruitment CTAs open the `/recruitment` public page rather than a first-visit modal. Its copy lives in
`web/src/i18n/locales/recruitment.fr.json` and `recruitment.en.json`. It uses the public header and footer,
works without the backend and links to the public events page.
