# Visual identity

## Assets

Located in the same file is multiple models of the logo
and background elements that could be used to decorate background

## Colors
Main color is the yellow

Noir : #000000
Jaune l'Atelier : #fab60a
Bleu sombre fond : #222838

## Text
Atkinson Hyperlegible: https://fonts.google.com/specimen/Atkinson+Hyperlegible

## Decorative linework

The three `forme_graphique_*.svg` files contain the same geometry in black, yellow and white:
two fans of 15 offset angular paths, joined by one short stroke. The complete view box is
`0 0 528.97 931.64`; line widths are 2.77 (fans) and 2.8 (join).

The web app exposes this artwork through `components/brand/BrandShape` and `BrandDecoration`.
They preserve the original paths, using `currentColor` instead of the source files' shared CSS
classes and IDs, so several decorations can safely coexist on a page. Full, upper and lower
sections are available; `ink` follows the light/dark theme, while yellow and white retain their
brand colours.

- Yellow is the primary accent: use it for actions, small details and thin linework.
- Decorations default to 14% opacity; 25% is suitable for open areas and 40% for a dark hero.
- Keep content surfaces quiet. Avoid large solid yellow backgrounds or decorations on every card.
- Decorations are non-interactive, hidden from assistive technology, and clipped independently of content.
- Icons accompany meaningful text. Language flags are visual hints beside the language names.
