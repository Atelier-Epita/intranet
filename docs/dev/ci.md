# CI/CD

Three Forgejo Actions workflows live in `.forgejo/workflows/` (runs on <https://git.lemaker.fr/>). Third-party actions are referenced by full `https://github.com/...` URL because the instance only mirrors the `actions/*` ones.

## `ci`

| Trigger | Profile |
| --- | --- |
| Pull request | fast |
| Push to `main` | long |
| Tag `v*` | long + release |
| Manual (`profile` input) | fast or long |

| Job | Fast | Long |
| --- | --- | --- |
| `cfg` | Selects the modules that changed | everything |
| `deps` | Go module checks | same |
| `meta` | buf lint, actionlint, hadolint | same |
| `golint` | golangci-lint per Go module | same |
| `gotest` | `go test` (unit + testcontainers integration) + coverage gate | same with `-race` |
| `web` | Biome, tsc, Vitest + coverage gate (the build is checked by `img`, and by `e2e` in the long profile) | same |
| `py` | ruff check/format, pytest + coverage gate | same, with tesseract installed |
| `docs` | Docusaurus typecheck (the build is checked by `img`) | same, with the build on `v*` tags |
| `e2e` | - | Playwright (Chromium, Firefox) |
| `img` | Every image built for amd64 (Go services, web, vision, docs) | same |
| `sonar` | Only when `SONAR_HOST_URL` is set | same, waits for the quality gate |
| `ok` | Single required check for branch protection | same |
| `pub` | - | On `v*` tags only, after `ok`: amd64 + arm64 images pushed to `git.lemaker.fr/<repo>-<name>` with SBOM and provenance |

Jobs only cover what changed: on pull requests the diff against the base branch, on pushes to `main` the diff against the previous head.

| Selected | When these change |
| --- | --- |
| Go module (`gotest`, `golint`) and its image | its own directory, `pkg/`, `go.work*`, `tools/go.mod`, `tools/go.sum` |
| Every Go module, `golint` only | `.golangci.yml` |
| Every Go image, `img` only | `services/Dockerfile`, `.dockerignore` |
| `services/mcp`, `gotest` only | any `services/*/openapi.yaml` (its test compares its copies with them) |
| `web`, its image, and `e2e` in the long profile (the API is mocked) | `web/` |
| `py` and the `vision` image | `services/vision/` |
| `docs` and its image | `docs/site/`, any `services/*/openapi.yaml` |
| Everything | `.forgejo/actions/`, `ci.yml` |

Manual runs and `v*` tags always select everything, so `pub` publishes every image.

The coverage threshold is 85% (repository variable `COV` overrides it). Go gates each module's total,
web gates lines and statements, Python uses pytest-cov's total.

`gotest` runs `ghcr.io/hadkaz/psmdb-no-avx:8.0.38-16` (Percona Server for MongoDB built without AVX) for its
testcontainers: some runners and the production cluster have no AVX, which stock MongoDB 5.0+ requires.

`services/finance` prints quotes with Typst, installed for its `gotest` job by `.forgejo/actions/typst`. The version and
checksum are read from `services/Dockerfile`, so that the tests run the version shipped in the image.

Caching: Go modules and build cache (`setup-go`), pnpm store (`setup-node`), uv cache, golangci-lint
results (own cache, saved when `golint` passes) and Playwright browsers. Docker layers are read from the registry cache image `git.lemaker.fr/<repo>-cache:<name>` and written to it on release tags.

Multi-arch images: the build stages of the Go services, web and docs run on the runner's own platform (`--platform=$BUILDPLATFORM`) and Go cross-compiles for the target. Only `vision` is built under QEMU, because its Python and apt packages are installed per architecture. Do not add a `RUN` to the final stage of the other images: it would run under emulation.

Image builds share one BuildKit builder per runner, `intranet-ci`, kept between jobs and limited to 20 GB. Its settings and BuildKit version are fixed when it is created: to change them, or to clear its cache, run `docker rm -f buildx_buildkit_intranet-ci0 && docker volume rm buildx_buildkit_intranet-ci0_state` on the runner while no image job is running. The next job recreates it.

`gotest` keeps a build and test cache per module, so Go only reruns the packages whose code, dependencies, environment variables or files changed (`(cached)` in the log). Results are saved when the job passes. Go does not track files outside the module or container images, so a test that depends on them must run with `-count=1`, as `services/mcp` does. Run the workflow manually to rerun every test.

Release publishing needs the secret `PKG_TOKEN`: a Forgejo access token with `write:package` scope, owned by the user who triggers the tag (the default job token cannot push packages).

## `helm`

Runs on changes under `deploy/helm/` and on `v*` tags. `lint` runs `helm lint --strict` and `kubeconform` on the chart with its defaults and with every file in `deploy/helm/intranet/ci/`. Helm 4 is installed by `.forgejo/actions/helm` (from `get.helm.sh`), as the runner images do not ship it. On `v*` tags, `pub` packages the chart with the tag as version and appVersion and uploads it to the Forgejo Helm registry of the owner (`https://git.lemaker.fr/api/packages/<owner>/helm`). Install with `helm repo add intranet https://git.lemaker.fr/api/packages/<owner>/helm`.

## `sec`

Manual only (Actions > sec > Run workflow). SARIF reports are kept as artifacts; Forgejo has no code scanning.

| Job | Tool |
| --- | --- |
| `go` | gosec and govulncheck per Go module |
| `osv` | osv-scanner on every lockfile |
| `trivy` | Trivy filesystem scan (vulnerabilities, secrets, misconfigurations) |
| `img` | Trivy scan of every built image |
| `semgrep` | Semgrep registry rulesets |
| `leaks` | gitleaks on the full git history |

## Self-hosted SonarQube

Create a project with key `intranet`, then set the repository variable `SONAR_HOST_URL` and the secret `SONAR_TOKEN`.
The `sonar` job imports the coverage of the test jobs (`sonar-project.properties`).

Locally, `make lint`, `make test` and `make security` run the same checks.
