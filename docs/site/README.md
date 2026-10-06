# Atelier Intranet documentation

Docusaurus 3 site: French user guide (`docs/guide`), English developer guide (`docs/dev`) and an API
reference generated from `services/*/openapi.yaml`.

```bash
pnpm install
pnpm start       # http://localhost:3000 (French)
pnpm start:en    # English locale
pnpm build       # generates the API pages, then builds both locales into build/
```

Requires Node 22.12+ and pnpm 11. Broken links fail the build.

Container image (static nginx, non-root, port 8080), from the repository root:

```bash
docker build -f docs/site/Dockerfile --build-context services=services -t atelier/docs docs/site
docker run --rm -p 8080:8080 atelier/docs
```

`DOCS_URL` (build argument and env var) sets the public URL (default `https://docs.atelier-maker.fr`).
