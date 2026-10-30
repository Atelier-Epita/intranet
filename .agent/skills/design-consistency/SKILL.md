# Atelier — design consistency

## Scope and references

Mandatory for frontend UI and UX changes in `web/src/`.
Before editing read `docs/specs/frontend.md`,
`docs/specs/style/visual_identity.md`, and
[patterns and acceptance checklist](references/patterns.md).

## Identity (do not redesign)

- Always use `web/src/components/Logo.tsx`. Never replace or redraw the official logo.
- Keep brand yellow `#fab60a`, dark blue `#222838`, Atkinson Hyperlegible.
- Use semantic Untitled UI/Tailwind tokens, not new raw colors in components.
- Reuse official `BrandShape` / `BrandDecoration` sparingly. Preserve the calm
  canvas gradient and the continuous logo/topbar surface.
- No generic AI aesthetic: no gratuitous glass, glowing cards, purple gradients,
  excessive shadows, random color cycling, or decorative fake metrics.

## UX rules

- Organize by user tasks: urgent actions first, contextual actions by the data they affect.
- Hide everything outside permissions (UI hiding never substitutes backend authorization).
- One primary action per context, clearly distinct destructive actions.
- Prefer existing `PageHeader`, `Card`, `DataTable`, `FilterBar`, `StatusBadge`,
  React Aria and Untitled UI elements. Avoid parallel versions of existing components.
- List pages remain pages; details, create/edit and confirmation use URL-addressable
  overlays. Preserve Back, close, escape, focus and unsaved-draft expectations.
- Make every view work with loading, empty, error, retry and success states.
- Lists remain paginated; do not pass client-side page filtering off as global search.
- Badges use text plus meaningful semantic status colors; no color-only signals.
- Forms need labels, helpers, inline errors, a clear save/cancel path.

## Responsive / a11y / internationalization

- Test widths 360, 768, 1280 and 1440px, long names and 200% zoom.
- Keep touch actions at least 44px tall; no horizontal page scroll or hidden primary action.
- Visible focus, keyboard traversal, Escape, semantic headings and accessible names.
- WCAG 2.2 AA contrast target, supported light/dark themes, reduced-motion option.
- French and English strings are always updated together.

## Quality gate

1. Inspect existing behavior, API permissions, and screenshots before editing.
2. Explain the top user jobs and component reuse in the PR.
3. Verify mobile, tablet, desktop, light/dark, long/empty/error content.
4. Keyboard-only and focus check; check touch targets and overlay dismissal.
5. Run `cd web && pnpm lint && pnpm typecheck && pnpm test && pnpm build`.
6. Run targeted Playwright journeys when environment allows.
7. Include before/after captures and remaining risks in the PR; don't invent test results.

**Definition of done:** usable, fast-to-scan, consistent with existing branding and
components, accessible, permission-aware, translated, and regression-tested.
