# Homepage design

The **Graph paper** design is the production design of the whole site: public pages in `web/src/pages/` and
`web/src/features/site/`, member area through `.paper` (grain only, no grid).

Textures use repeated SVG grain/lines/dots, never gradients. The stool drawing has no controls or hotspots:
native CSS scroll timelines move its parts. Browsers without scroll timeline support use a passive,
requestAnimationFrame-coalesced fallback that listens only while the drawing is near the viewport.
Reduced motion freezes the assembly. The drawing remains decorative and cannot capture keyboard focus.

The six poles have separate sections with an illustrated image placeholder and a short text block.
Replace drawings by filling `POLE_IMAGES` in `web/src/features/site/PoleSections.tsx` with local or S3 image
URLs. Edit their copy in `web/src/i18n/locales/site.fr.json` (English: `site.en.json`), which also holds the
main-page copy.

Recruitment CTAs open the `/recruitment` public page rather than a first-visit modal. Its copy lives in
`web/src/i18n/locales/recruitment.fr.json` and `recruitment.en.json`. It uses the public header and footer,
works without the backend and links to the public events page.
