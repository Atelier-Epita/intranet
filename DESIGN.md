---
name: Atelier Intranet
description: Drawing-paper intranet for a student makerspace; quiet ruled sheets, dark-blue ink, yellow used only for actions and marks.
colors:
  atelier-yellow: "#fab60a"
  atelier-yellow-hover: "#fbbf2a"
  atelier-yellow-deep: "#b37506"
  atelier-yellow-ink: "#8f5b0c"
  night-blue: "#222838"
  ink: "#222838"
  ink-muted: "#565c68"
  drawing-paper: "#f4f6f8"
  paper-soft: "#e4e9ee"
  paper-line: "#b6c1cc"
  night-paper: "#222838"
  night-paper-soft: "#303d52"
  night-paper-line: "#526078"
  night-ink: "#f5f3ed"
  night-ink-muted: "#c0c5d0"
  blue-wash: "#eaf0fb"
  blue-ink: "#30569b"
  teal-wash: "#e4f3ed"
  teal-ink: "#206655"
  warm-wash: "#fff4d8"
  warm-ink: "#785214"
  violet-wash: "#f0eafa"
  violet-ink: "#725197"
  rose-wash: "#fbece6"
  rose-ink: "#974d39"
typography:
  display-xs:
    fontFamily: "Atkinson Hyperlegible, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: "2rem"
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Atkinson Hyperlegible, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: "1.75rem"
  body:
    fontFamily: "Atkinson Hyperlegible, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: "1.5rem"
  label:
    fontFamily: "Atkinson Hyperlegible, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: "1.25rem"
rounded:
  sm: "4px"
  md: "8px"
  lg: "8px"
  xl: "12px"
  2xl: "16px"
  full: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "24px"
  xl: "32px"
  sidebar: "12rem"
  topbar: "4.5rem"
components:
  button-primary:
    backgroundColor: "{colors.atelier-yellow}"
    textColor: "#000000"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    padding: "10px 16px"
  button-primary-hover:
    backgroundColor: "{colors.atelier-yellow-hover}"
  button-secondary:
    backgroundColor: "#ffffff"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    padding: "10px 16px"
  card:
    backgroundColor: "#ffffff"
    textColor: "{colors.ink}"
    rounded: "{rounded.xl}"
    padding: "16px 20px"
  modal:
    backgroundColor: "#ffffff"
    rounded: "{rounded.2xl}"
    padding: "24px"
  nav-item:
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "0px"
    padding: "10px 16px"
    height: "44px"
  status-badge:
    backgroundColor: "{colors.blue-wash}"
    textColor: "{colors.blue-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
---

# Design System: Atelier Intranet

## Overview

**Creative North Star: "The Workshop Drafting Table"**

Every screen is a sheet of drawing paper on a bench: a flat, faintly grained pale-grey ground, ruled lines, dark-blue ink,
and one yellow pencil mark for the thing you can do next. Work records (tools, borrowings, projects, invoices) sit on
that sheet as quiet, legible cards. Public pages add a drafting grid and angular brand linework; the member area keeps
the grain and drops the grid so dense lists stay calm.

The system is built from Untitled UI React components on React Aria and Tailwind v4, re-skinned entirely to the brand.
The mood is calm, practical, legible. It rejects the Untitled default purple, large solid yellow fields, decoration on every
card, and the hand-made, overlapping, page-heavy UI of the first frontend. Depth comes from colour washes and hairline
rings, not from drop shadows.

**Key Characteristics:**
- Flat paper ground with static SVG grain; never gradients.
- Dark-blue ink for text and brand-coloured text in light mode; yellow carries actions and small marks only.
- Rounded content (cards, inputs, buttons, modals) against a rectangular, left-barred sidebar.
- Blue, teal and warm washes tint dashboard cards and stats; yellow stays the one brand accent.
- Atkinson Hyperlegible everywhere, for legibility first.
- Light by default with a full dark theme from the same tokens.

## Colors

A cool paper-and-ink palette with a single warm accent.

### Primary
- **Atelier Yellow** (#fab60a): primary buttons (with black text, 11.8:1), active-nav left bar, drafting marks, checkbox accent, thin brand linework, and focus ring in dark mode. Never text on a light background (1.8:1).
- **Atelier Yellow Hover** (#fbbf2a): hover of solid yellow.
- **Deep Amber** (#b37506) and **Amber Ink** (#8f5b0c): the darker yellows for badges and icon foreground on light surfaces.

### Neutral
- **Night Blue** (#222838): the brand dark blue. Ink and brand text in light mode, focus ring in light mode, header and brand-section surface, and the paper itself in dark mode.
- **Drawing Paper** (#f4f6f8), **Paper Soft** (#e4e9ee), **Paper Line** (#b6c1cc): page ground, quiet inset areas, and ruled lines (page heading underline, dividers).
- **Ink Muted** (#565c68): secondary text on paper.
- Dark counterparts: **Night Paper** (#222838), **Night Paper Soft** (#303d52), **Night Paper Line** (#526078), **Night Ink** (#f5f3ed), **Night Ink Muted** (#c0c5d0).
- Grey scale tinted toward the brand dark blue (neutral-25 #fbfbfc to neutral-950 #222838).

### Tertiary (wash and ink pairs)
- **Blue** (#eaf0fb wash, #30569b ink), **Teal** (#e4f3ed, #206655), **Warm** (#fff4d8, #785214), **Violet** (#f0eafa, #725197), **Rose** (#fbece6, #974d39): event types, dashboard widgets (cards cycle blue, warm, teal), stat tones. Each has a dark-theme counterpart.

### Named Rules
**The Pencil Mark Rule.** Yellow is for the next action and small marks (a 0.5rem drafting square before an eyebrow, a 4px section bar, an active-nav bar). If more than a thin slice of a screen is yellow, remove some.
**The Ink-Not-Yellow Rule.** Brand text and focus rings are dark blue in light mode and yellow in dark mode; yellow text on light surfaces is forbidden for contrast.
**The Tokens Only Rule.** No hard-coded colours in components or images; use semantic tokens so the dark theme and extensions like Dark Reader work.

## Typography

**Display / Body / Label Font:** Atkinson Hyperlegible (400 and 700, with system-ui fallback). One family for everything; its open letterforms suit a volunteer audience and small labels.

### Hierarchy
- **Display** (700, 1.5rem / 2rem, -0.02em): page `h1` in `PageHeader`. Larger Untitled display sizes (up to 4.5rem) exist for public hero use.
- **Title** (600, 1.125rem / 1.75rem): modal titles and card headings (`text-lg` / `text-md`).
- **Body** (400, 1rem / 1.5rem): default text; secondary lines at 0.875rem in tertiary colour.
- **Label** (600, 0.875rem / 1.25rem): buttons, nav items (bold), badges, table headers.
- Numbers use tabular figures in stat tiles.

## Layout

Member area: 12rem sidebar resizable from 11.25 to 17rem (icons only at 4.5rem), its text fitted to the longest label, 4.5rem topbar, content over the whole width. The root size grows with the screen (`styles/global.css`). Module list pages are the only full pages; details,
forms and confirmations open in centred modals driven by URL search params. Below `lg` the shell becomes a one-hand
mobile layout: bottom bar, panels rising from the bottom, folded filters, pinned actions. Breakpoints: 320, 600, then Tailwind
defaults; no overlap from 360px upward. Spacing follows the 4px Tailwind scale (cards use 16px mobile, 20px from `sm`).
Page headings carry a 1px paper-line underline and a 24px bottom margin.

## Elevation & Depth

Flat paper with hairline rings. Cards use a 1px secondary ring plus a barely-visible shadow; only overlays are lifted.

**Shadow Vocabulary**
- **Card** (`0 1px 2px rgba(0,0,0,0.05)`, plus 1px secondary ring): cards, stat tiles.
- **Control** (skeuomorphic xs): buttons.
- **Modal** (`shadow-xl`, with a 6px blurred 70% overlay): modals. A modal over another one only dims it (40%, no blur).

### Named Rules
**The Static Texture Rule.** Grain and grid are static repeating SVG tiles behind content, never gradients, and never over text.

## Shapes

Modern rounded content, rectangular navigation. Buttons and inputs 8px, cards 12px, modals 16px (top corners only on phones), badges fully pill-shaped. The sidebar items are square-edged with a 4px yellow left bar when current. Accent edges (3px top border on cards, 3px left border on stat tiles, 4px left bar on section headings) are the ruled-sheet signature. The angular `BrandShape` / `BrandDecoration` linework (two fans of 15 offset paths) appears at 14% opacity in page title areas and heroes, non-interactive and hidden from assistive technology.

## Components

### Buttons
Rounded 8px, label type, skeuomorphic xs shadow. Primary is solid yellow with black text; secondary is white with an inset ring; destructive is solid error red; link variants are text-only. Sizes sm, md, lg, xl, with hit areas at least 44px on touch.

### Cards
White surface, 12px radius, 1px ring, 3px coloured top rule tinted by wash colour, header tinted 45% with the wash. Dashboard widgets cycle blue, warm, teal.

### Stat tiles
Rounded 12px, 3px left border and a 35% wash by tone (blue default, teal success, warm/brand, error), featured icon, tabular figure in display-xs.

### Navigation
Sidebar items are rectangular, 44px minimum, bold label, 4px transparent left border turning yellow when current, hover on `bg-primary_hover`. Modules with sections show a small chevron and open them in a panel beside the item, with the same rectangular rows. The panel has the 3px rule and tinted header of a card (Finances teal, Ventes warm, Administration blue), an icon tile per section, filled on hover, and hairlines between groups. Mobile uses a bottom bar with home, two modules, a QR reader button and menu. The button opens a sheet with the camera already running, the label code field, then the creation shortcuts.

### Modals
The only overlay: details, forms and confirmations share `AppModal`; there are no side panels. Hung from the top of the screen (8vh), so the header and tabs stay put while the height follows the content up to the screen height; never a fixed height, so short tasks leave no blank area. Widths: sm 31rem (confirmations), md 46rem (short forms, multi-step tasks), lg 62rem (long forms), xl 57 to 66rem with the screen (details). All but sm are resized from their right edge. Content is drawn 10% larger than on the pages (`modal-scale`: text, icons, controls and gaps together), so body text is 15.4px. Inside, `Columns` and `DetailList` add columns from the width of the modal, not of the screen. 16px radius, blurred backdrop. On phones, a sheet rises from the bottom, as tall as its content. Backdrop click, Escape and close button dismiss. State lives in the URL.

### Windows on phones
Details, steps and long forms (`fill`, by default `lg` and `xl`) take the whole height; confirmations and short forms stay as tall as their content. The room is used, not left blank: values at 17.6px, choices as cards, photo buttons as tiles.

A swipe down closes them, as the handle at the top shows; after typing, only from the header, so scrolling never discards a form.

### Actions on phones
One rule for every window: a single line pinned to the bottom, never a stack. Details use `ActionBar`: the main action fills the line, "Plus" opens the others as a list of 52px rows, destructive ones last and red. Forms and steps use the footer of the modal: back or cancel, then the main button filling the rest; a third button hides the one that only closes. Buttons inside the content (`ActionRow`) form two even columns, an odd last one across both.

### Status badges
Pill badges with optional leading dot, tones gray, brand, success, warning, error, blue; brand badges use darker yellow text.

### Page header
`h1` in display-xs, muted lead text, right-aligned actions that wrap under the title on phones, optional upper brand linework.

## Do's and Don'ts

### Do:
- **Do** use Untitled UI components and the existing `Card`, `StatCard`, `StatusBadge`, `PageHeader`, `AppModal` wrappers before building anything new.
- **Do** put yellow (#fab60a) on primary actions with black text, and on small marks only.
- **Do** keep sidebar items rectangular while everything else is rounded (8px, 12px, 16px).
- **Do** use semantic colour tokens and the `.paper` surface; provide a dark counterpart for every colour.
- **Do** pair meaningful icons with navigation and category labels.
- **Do** open details, forms and confirmations in URL-driven centred modals.

### Don't:
- **Don't** let the Untitled default purple appear anywhere; brand tokens map to yellow and dark blue.
- **Don't** use large solid yellow backgrounds or brand decoration on every card.
- **Don't** set yellow text on light backgrounds.
- **Don't** use gradients for texture, or hard-coded colours in components and images.
- **Don't** add full pages for details or forms; list pages are the only full pages.
- **Don't** let elements overlap at any width from 360px.
