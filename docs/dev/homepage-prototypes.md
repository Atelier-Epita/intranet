# Homepage design studies

The **Graph paper** (`kit-grid`) variation is now the production design of the whole site: public pages in
`web/src/pages/` and `web/src/features/site/`, member area through `.paper` (grain only, no grid). The studies below
remain available for comparison.

Open `/designs` to compare three variations of the chosen kit direction. The query parameter `concept`
accepts `kit` (Paper, default), `kit-grid` (Graph paper) and `kit-print` (Screen print).
The earlier `club`, `arcade`, `journal`, `bench` and `house` concepts remain in the previous-studies group.
Each selection has a shareable URL. These are proposals, with sample
events and illustrative photographs labelled in the interface. They do not make backend requests.

## Directions

### Kit variations (third iteration)

- **Paper**: a continuous drawing-paper canvas, fine grain and alternating image/text pole sections.
- **Graph paper**: light drafting grid, a larger assembly, ruled event tickets and left-aligned illustrated
  pole sheets. The grid follows the theme instead of introducing a dark hero in light mode.
- **Screen print**: halftone dots, bold type, local yellow panels and cut-out image frames.

All three use a coherent surface palette from header to footer, with a corresponding dark palette.
Textures use repeated SVG grain/lines/dots, never gradients. The stool has no controls or hotspots:
native CSS scroll timelines move its parts. Browsers without scroll timeline support use a passive,
requestAnimationFrame-coalesced fallback that listens only while the drawing is near the viewport.
Reduced motion freezes the assembly. The drawing remains decorative and cannot capture keyboard focus.

The six poles have separate sections with an illustrated image placeholder and a short text block.
Replace drawings by filling `POLE_IMAGES` in `web/src/features/site/PoleSections.tsx` (production) or
`web/src/pages/designs/PoleSections.tsx` (study) with local or S3 image URLs. Edit their copy in
`web/src/i18n/locales/kit.fr.json` (English: `kit.en.json`), which also holds the production main-page copy.

Recruitment CTAs open the `/recruitment` public page rather than a first-visit modal. Its short
copy is intentionally easy to replace in `web/src/i18n/locales/recruitment.fr.json` and
`recruitment.en.json`. It uses the public header and footer, works without the backend and links to the
public events page. There is no simulated application form or submission.

### Playful directions (second iteration)

Feedback called for less editorial/corporate styling, a stronger workshop identity and earlier events.
The three new proposals use Atkinson Hyperlegible throughout, brand yellow (#fab60a), dark blue (#222838),
the actual logo and existing angular artwork. No stock photography in this iteration.

- **Club / Le QG**: bold student-poster masthead, large logo sticker, offset print-style shadows and event tickets.
- **Kit / Le kit**: the original stool-assembly direction selected for the third iteration above.
- **Arcade / Mode jeu**: events-first dashboard, workshop selector styled as tactile control keys,
  plus a discovery button cycling through the six real poles. Events precede the controls on mobile.

All proposals include an early event list, with local site filters and event dialogs. The full
24-hour calendar is available in a native disclosure, mounted only on opening. The illustrative dataset
is shared between list and calendar; it includes both sites. Old proposals remain available for comparison.

### Original directions

- **Journal**: editorial hierarchy, Fraunces display type, monochrome metalworking
  photography, fine rules, numbered workshop index. Strong identity with a restrained component vocabulary.
- **Bench**: Space Grotesk display type, dark brand-blue drawing surface, original axonometric printer
  illustration, fabrication references and compact rows. Best continuity with inventory and machine screens.
- **House**: existing Atkinson type, paper-like photo framing and a yellow note, reversed hero composition,
  activity index and first-visit invitation. Most approachable for newcomers.

The comparison dialog explains the rationale and tradeoff of each. All proposals preserve the existing
logo, French/English controls, dark mode, keyboard focus, mobile layouts and a full-day Schedule-X calendar.
The calendar is populated by explicit demonstration data. Navigating the calendar moves the sample week;
clicking an event opens its demonstration details. Workshop and visit actions open accessible dialogs.

## Reference and decisions

Reference: [Jacob Perks, How to stop your frontend looking AI-generated](https://medium.com/design-bootcamp/how-to-stop-your-frontend-looking-ai-generated-efbb9681a6a2).

Applied principles: intentional contrasting typography, one brand accent, flat surfaces, asymmetrical
hierarchy, activity-specific copy, fewer boxed sections, no invented testimonials or statistics, meaningful
interaction states, semantic landmarks, reduced-motion support. Prototype surfaces deliberately explore
flat backgrounds; their CSS is route-scoped. Atkinson stays the body face because it is part of the brand.
The technical concept retains brand blue rather than copying a generic startup palette.

## Assets

Assets are local to `web/public/designs/` so previews do not depend on third-party image/font requests.

- Metalworking photograph: [Unsplash source](https://images.unsplash.com/photo-1504917595217-d4dc5ebe6122).
- Craft table photograph: [Unsplash source](https://images.unsplash.com/photo-1452860606245-08befc0ff44b).
- Both photos are illustrative stock, not photographs of the association. See the
  [Unsplash license](https://unsplash.com/license). Replace with approved association photography for production.
- Fraunces 600 and Space Grotesk 700 from Google Fonts; SIL Open Font License texts accompany the fonts.
- Printer diagram is original SVG; the logo and decorative linework reuse existing association artwork.

Implementation: `web/src/pages/designs/`, entry route `web/src/routes/designs.tsx`. The route is marked
`noindex, nofollow`. Promoting a chosen concept to `/` is a separate decision after visual review.
