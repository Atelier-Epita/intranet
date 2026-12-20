# Atelier Intranet — web

Frontend of the intranet: TanStack Start (React 19) with selective SSR.
Public pages (`/`, `/events`, `/legal-notice`, `/privacy`, `/login`) are
server rendered and HTTP cached; the private app (`/app/*`) is client rendered (`ssr: false`)
and split per route. Specs: [`docs/specs/frontend.md`](../docs/specs/frontend.md).

## Quick start

```sh
pnpm install
cp .env.example .env   # optional
pnpm dev               # http://localhost:3000
```

The API gateway is expected at `VITE_API_URL` (default `http://localhost:8080`).
Without it, public pages render with "information unavailable" fallbacks.

## Scripts

| Script           | Purpose                                   |
| ---------------- | ----------------------------------------- |
| `pnpm dev`       | Dev server with HMR                       |
| `pnpm build`     | Client assets + self-contained SSR bundle |
| `pnpm start`     | Run the built SSR server (`server.mjs`)   |
| `pnpm lint`      | Biome lint + format check                 |
| `pnpm format`    | Biome format (write)                      |
| `pnpm typecheck` | TypeScript                                |
| `pnpm test`      | Vitest unit tests (files share a worker)  |
| `pnpm test:cov`  | Vitest unit tests with coverage           |
| `pnpm test:e2e`  | Playwright smoke test (`npx playwright install` first) |

## Environment

| Variable           | Where   | Description                                         |
| ------------------ | ------- | --------------------------------------------------- |
| `VITE_API_URL`     | runtime | API base URL used by the browser (the SSR server hands it to the page; the build-time value is only a fallback) |
| `API_INTERNAL_URL` | runtime | API base URL used by the SSR server (optional)      |
| `PUBLIC_WEB_URL`   | runtime | Public site URL for absolute link preview tags (`og:url`, `og:image`); without it they are relative and Discord shows no image |
| `PORT`, `HOST`     | runtime | SSR server listen address (default `0.0.0.0:3000`)  |

## Docker

```sh
docker build --build-arg VITE_API_URL=https://api.example.org -t atelier-web .
docker run -p 3000:3000 -e API_INTERNAL_URL=http://gateway:8080 atelier-web
```

## Layout

- `src/routes/` file routes (`_public` layout = SSR pages, `app` = private shell)
- `src/api/` typed API client (cookie session, RFC 9457 errors, cursor lists)
- `src/app/` private shell (sidebar, top bar, search, notifications, user menu)
- `src/components/` shared building blocks (see below); `src/components/ui/` vendored
  [Untitled UI React](https://github.com/untitleduico/react) sources (MIT, imported as `@ui/...`)
- `src/i18n/locales/` `fr.json` (default) and `en.json`; shared components use `ui.*.json`
- `src/styles/` Tailwind entry (`global.css`), Untitled theme, brand overrides (`brand.css`: the
  only place with raw colours) and `legacy.css` (classes of pages not migrated yet)

## UI conventions

Tailwind CSS v4 + Untitled UI components on React Aria. Use the Untitled semantic utilities
(`bg-primary`, `text-secondary`, `ring-secondary`, `bg-brand-solid`…) so light / dark themes work;
no CSS modules in new code. Rounded components; the sidebar keeps rectangular items. Pages render
inside `<main class="legacy-flow">`, which restores element margins for legacy markup; new
components set `data-ui` on their root to opt out.

List pages are the only full pages. Details, create / edit forms and confirmations open in a
**modal or slide-out driven by the URL** (deep-linkable, Back closes):

```tsx
const memberModal = useRouteOverlay('member'); // ?modal=member&id=…
<DataTable label={t('members.title')} columns={columns} rows={page.data?.items}
  getRowId={(m) => m.id} isLoading={page.isPending} error={page.error} onRetry={page.refetch}
  onRowAction={(m) => memberModal.open({ id: m.id })}
  rowActions={(m) => [{ id: 'delete', label: t('common.delete'), destructive: true,
    onAction: async () => { if (await confirm({ title: t('members.deleteTitle'), destructive: true })) remove.mutate(m.id); } }]}
  pagination={cursor.props(page.data?.next_cursor)} />
<RouteModal name="member" title={t('members.detail')} size="lg">
  {({ id }) => <MemberDetails id={id} />}
</RouteModal>
```

Forms: `FormModal` (or `variant="slideout"`) + fields from `components/form` (`TextInput`,
`TextAreaField`, `SelectField`, `CheckboxField`, `ToggleField`, `DateField`, `DateRangeField`,
`FileUpload`, `AsyncPicker`). Fields take a validation code in `error`; merge client and server
codes with `mergeFieldErrors(clientErrors, mutation.error)`. Feedback after a mutation:
`toast.success(t('…'))`. Confirmations: `const confirm = useConfirm()`. Other blocks:
`PageHeader`, `FilterBar` (+ `NarrowSearch`), `Card`, `StatCard`, `StatusBadge`, `EmptyState`,
`Pagination`, `QueryState`, `ProblemAlert`. Test URL-driven components with
`renderWithRouter(ui, { url })` (`src/test/router.tsx`).

### Brand decorations

`BrandShape` preserves the 31 paths shared by `docs/specs/style/forme_graphique_*.svg`.
Use `part="full" | "upper" | "lower"` and `tone="yellow" | "ink" | "white" | "inherit"`.
It is decorative, scales with its view box, and introduces no global SVG styles or IDs.

`BrandDecoration` positions and clips a shape inside a **relative** parent. Keep content above
it with `relative z-10`; the decoration never intercepts clicks. It accepts `placement` (right
or any corner), `size` (`sm`, `md`, `lg`), `mirrored`, and `intensity` (`subtle`, `soft`, `accent`).
Default opacity is 14%; reserve the 40% accent for dark heroes, using one decoration per section.

```tsx
import { BrandDecoration } from './components/brand/BrandDecoration';

<section className="relative rounded-xl bg-primary p-6">
  <BrandDecoration part="upper" placement="top-right" size="sm" />
  <div className="relative z-10">{/* title, text and actions */}</div>
</section>
```

`PageHeader` includes a subtle decoration by default (`decorated={false}` opts out).
`LanguageFlag` adds a small SVG flag to the native language picker; language names remain visible
and accessible, with no dependency on emoji rendering or external flag images.
