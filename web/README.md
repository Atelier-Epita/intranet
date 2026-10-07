# Atelier Intranet — web

Frontend of the intranet: TanStack Start (React 19) with selective SSR.
Public pages (`/`, `/evenements`, `/mentions-legales`, `/confidentialite`, `/connexion`) are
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
| `pnpm test`      | Vitest unit tests with coverage           |
| `pnpm test:e2e`  | Playwright smoke test (`npx playwright install` first) |

## Environment

| Variable           | Where   | Description                                         |
| ------------------ | ------- | --------------------------------------------------- |
| `VITE_API_URL`     | build   | API base URL used by the browser                    |
| `API_INTERNAL_URL` | runtime | API base URL used by the SSR server (optional)      |
| `PORT`, `HOST`     | runtime | SSR server listen address (default `0.0.0.0:3000`)  |

## Docker

```sh
docker build --build-arg VITE_API_URL=https://api.example.org -t atelier-web .
docker run -p 3000:3000 -e API_INTERNAL_URL=http://gateway:8080 atelier-web
```

## Layout

- `src/routes/` file routes (`_public` layout = SSR pages, `app` = private shell)
- `src/api/` typed API client (cookie session, RFC 9457 errors, cursor lists)
- `src/app/` private shell (search bar, user menu, navigation)
- `src/components/` reusable components (`Pagination`, `NarrowSearch`, `Spoiler`, …)
- `src/i18n/locales/` `fr.json` (default) and `en.json`
- `src/styles/tokens.css` design tokens — the only place with raw colour values
