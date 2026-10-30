# Continuous integration

The `.github/workflows/ci.yml` workflow runs on every pull request, each push
to `main`, and on manual dispatch.

## Required checks

| Job | What it verifies |
| --- | --- |
| Web / lint, types, unit tests, build | Frozen pnpm install, Biome, TypeScript, Vitest coverage, Vite production build |
| Go / golangci-lint | The repository's shared `.golangci.yml` in every Go service and `pkg` |
| Go / tests (core, operations, finance-and-projects, platform) | Every Go module's unit and integration tests, including testcontainers with Docker |
| Go / production builds | `make build` with the same static tags as local release builds |
| Web / Playwright Chromium | Existing Chromium E2E flows, including the real Go label renderer |

Go uses the version in `go.work` and Node uses version 22 with pnpm 11.28.3,
matching `web/package.json`. All jobs run on GitHub-hosted Ubuntu runners;
no repository secrets are needed.

Integration tests start Docker containers and therefore require a Docker
daemon. GitHub-hosted Ubuntu runners provide Docker by default. Browser tests
also install the Chromium dependencies; they are only run after the fast web
checks pass. Failing Playwright tests upload their traces and reports for seven
days.

## Reproduce locally

```sh
make lint          # Go lint + Biome + TypeScript
make test          # Go integration tests + Vitest, requires Docker
make build         # Go static service builds

cd web
pnpm install --frozen-lockfile
pnpm build
pnpm exec playwright install chromium
pnpm exec playwright test --project=chromium
```

After merging the workflow, configure GitHub's ruleset or branch protection
for `main` to **require the CI checks** before merging. CI reports a result
without changing branch protection or deploying anything. The workflow does
not publish container images or require deployment credentials.
