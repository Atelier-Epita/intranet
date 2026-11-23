# CI/CD

Two GitHub Actions workflows live in `.github/workflows/`.

## `ci`

| Trigger | Profile |
| --- | --- |
| Pull request | fast |
| Push to `main` | long |
| Tag `v*` | long + release |
| Manual (`profile` input) | fast or long |

| Job | Fast | Long |
| --- | --- | --- |
| `meta` | buf lint, actionlint, hadolint | same |
| `golint` | golangci-lint per Go module | same |
| `gotest` | `go test` (unit + testcontainers integration) + coverage gate | same with `-race` |
| `web` | Biome, tsc, Vitest + coverage gate, Vite build | same |
| `py` | ruff check/format, pytest + coverage gate | same, with tesseract installed |
| `docs` | Docusaurus typecheck + build (artifact `docs`) | same |
| `e2e` | - | Playwright (Chromium, Firefox) |
| `img` | Every image built for amd64 (Go services, web, vision, docs) | same |
| `sonar` | Only when `SONAR_HOST_URL` is set | same, waits for the quality gate |
| `ok` | Single required check for branch protection | same |
| `pub` | - | On `v*` tags only, after `ok`: amd64 + arm64 images pushed to `ghcr.io/<repo>/<name>` with SBOM and provenance |

The coverage threshold is 85% (repository variable `COV` overrides it). Go gates each module's total,
web gates lines and statements, Python uses pytest-cov's total.

`gotest` runs on `ubuntu-22.04`: MongoDB 8.0.21 and later (the tests use `mongo:9.0.2`) refuses to start on
the `ubuntu-latest` kernel (`7.0.0-azure`, kernels 6.19 to 7.0.13 are rejected, SERVER-136848). Move it back to
`ubuntu-latest` once that is fixed upstream.

Caching: Go modules and build cache (`setup-go`), pnpm store (`setup-node`), uv cache, golangci-lint
cache, Playwright browsers and Docker layers (`type=gha`, one scope per image).

## `sec`

Manual only (Actions > sec > Run workflow). The `up` input uploads results to GitHub code scanning
(needs code scanning enabled; disable it otherwise). SARIF reports are always kept as artifacts.

| Job | Tool |
| --- | --- |
| `codeql` | CodeQL (`security-extended`) for Go, TypeScript, Python, Actions |
| `go` | gosec and govulncheck per Go module |
| `osv` | osv-scanner on every lockfile |
| `trivy` | Trivy filesystem scan (vulnerabilities, secrets, misconfigurations) |
| `img` | Trivy scan of every built image |
| `semgrep` | Semgrep registry rulesets |
| `leaks` | gitleaks on the full git history |

## Self-hosted SonarQube

1. Run SonarQube Community Build on your infrastructure and create a project with key `intranet`.
2. Set the repository variable `SONAR_HOST_URL` and the secret `SONAR_TOKEN`.

The `sonar` job then imports Go, web and Python coverage from the test jobs (`sonar-project.properties`).

## Reproduce locally

```sh
make lint
make test
make security
```
