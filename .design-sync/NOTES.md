# design-sync notes (Atelier intranet)

- `web/` is an app, not a library: no dist entry, no Storybook. Package shape, synth-entry mode (`entry` is a nonexistent path so the converter bundles `web/src/components/**` directly). Generated `.d.ts` props are empty `[key: string]: unknown`, so props live in `config.dtsPropsFor` (hand-written from source).
- CSS: Tailwind v4 is compiled by `pnpm build` in `web/`; `buildCmd` copies `dist/client/assets/global-*.css` to `web/dist/ds-global.css`, which is `cssEntry`. Run buildCmd before every sync so CSS matches source.
- i18n: components call `useTranslation`. `.design-sync/i18n-init.ts` (via `extraEntries`) initialises i18next with the French resources inside the bundle.
- Excluded from components (not components): Dialog, Modal, ModalOverlay, Tabs.
- Fonts: Atkinson Hyperlegible via `extraFonts`. `Roboto Mono` is only a fallback in the mono stack; accepted as a runtime font prefix, not shipped.
- Tooltip/AppModal/ConfirmDialog/Dropdown use `cardMode: single` with a viewport; wide or form components use `column`.
- Authored previews (32): Button, Badge, Card, Input, TextArea, Select, Checkbox, Toggle, TextField, TextAreaField, SelectField, Label, Avatar, AvatarLabelGroup, Dot, Notice, StatCard, StatusBadge, EmptyState, PageHeader, Skeleton, FeaturedIcon, Tooltip, AppModal, ConfirmDialog, Pagination, FilterBar, DataTable, Table, Dropdown, Timeline, DetailList. Others ship the floor card.
- Dot takes colour from `currentColor`; previews wrap it in a `text-fg-*` span. Checkbox `isInvalid` has no visual change.

## Known render warns (accepted, unauthored floor cards)
RENDER_BLANK/THIN: VerifiedTick, BrandShape, ButtonUtility, CloseButton, BadgeWithIcon, CheckboxBase, CheckboxField, InputPrefix, Logo, NavItemBase, RangePresetButton, TableRowActionsDropdown, TooltipTrigger, LoadingIndicator.

## Re-sync risks
- `dtsPropsFor` is hand-copied from source and goes stale when component props change.
- Tailwind classes ship only if used in app source; new classes need a rebuild of `web/`.
- Previews tied to French sample copy and Untitled UI class names.
- Expect all grades to clear if `extraEntries`, `provider` or `overrides` change.
