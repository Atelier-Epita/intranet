# CI/CD

Four Forgejo Actions workflows live in `.forgejo/workflows/` (runs on <https://git.lemaker.fr/>):

| Workflow | Runs | Purpose |
| --- | --- | --- |
| `ci` | on every change and release | Lint, tests, images, publication |
| `helm` | on chart changes and releases | Chart checks and publication |
| `sec` | **by hand only** | Security scans |
| `qa` | **by hand only** | SonarQube analysis |

Third-party actions are referenced by full `https://github.com/...` URL because the instance only mirrors the `actions/*` ones.

Everything external is pinned: actions by commit (version in a comment), images by digest next to the tag, downloaded binaries by SHA-256, tools run with `go run` by version (checked by the Go checksum database). A tag alone can be moved. Renovate updates them (see below). By hand:

```sh
git ls-remote --tags https://github.com/<owner>/<action> 'v7*'   # the commit is the "^{}" line when there is one
docker buildx imagetools inspect <image>:<tag> --format '{{.Manifest.Digest}}'
```

## Dependency updates

The Renovate bot of [`Atelier/renovate-config`](https://git.lemaker.fr/Atelier/renovate-config) opens the pull requests, on Monday morning. `renovate.json` extends its shared preset with what is specific to this repository:

- Minor and patch updates are grouped per area (Go, web, docs, vision, CI). Major ones wait for a tick in the dependency dashboard issue.
- An image used by `docker-compose.yml`, the Helm chart and the integration tests is updated everywhere in one pull request.
- `protobuf` and `connect` updates need `make generate`, and Helm needs its new SHA-256 by hand: the pull request says so.
- The `overrides` of `docs/site/pnpm-workspace.yaml` are maintained by hand.
- `go mod tidy` is not run: the services import `pkg` through `go.work` only.

After a change, check the file with `npx --package renovate -- renovate-config-validator --strict --no-global`.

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
| `deps` | Downloads the Go modules and saves the shared Go caches | same |
| `meta` | buf lint, actionlint, hadolint | same |
| `golint` | golangci-lint per Go module | same |
| `gotest` | `go test` (unit + testcontainers integration) + coverage gate | same with `-race` |
| `web` | Biome, tsc, Vitest + coverage gate (the build is checked by `img`, and by `e2e` in the long profile) | same |
| `py` | ruff check/format, pytest + coverage gate | same, with tesseract installed |
| `docs` | Docusaurus typecheck (the build is checked by `img`) | same, with the build on `v*` tags |
| `e2e` | - | Playwright (Chromium, Firefox) |
| `img` | Every image built for amd64 (Go services, web, vision, docs) | same |
| `ok` | Single required check for branch protection | same |
| `pub` | - | On `v*` tags only, after `ok`: amd64 + arm64 images pushed to `git.lemaker.fr/<repo>-<name>` with SBOM and provenance |
| `chart` | - | On `v*` tags only, after `pub`: the `helm` workflow, which publishes the chart |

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

`gotest` runs `ghcr.io/hadkaz/psmdb-no-avx` (Percona Server for MongoDB built without AVX) for its
testcontainers: some runners and the production cluster have no AVX, which stock MongoDB 5.0+ requires.

`services/finance` prints quotes with Typst, installed for its `gotest` job by `.forgejo/actions/typst`. The version and
checksum are read from `services/Dockerfile`, so that the tests run the version shipped in the image.

Caching: Go toolchain and modules (`.forgejo/actions/go`), pnpm store (`.forgejo/actions/node`), uv cache, golangci-lint
results (own cache, saved when `golint` passes) and Playwright browsers. Docker layers are read from the registry cache image `git.lemaker.fr/<repo>-cache:<name>` and written to it on release tags.

The Go modules have two shared caches, so that `gotest` does not load those of the tools:

| Cache | Content | Used by |
| --- | --- | --- |
| `go-services-*` | toolchain, modules of `pkg` and the services | `gotest` and the other Go jobs |
| `go-tools-*` | toolchain, every module, build cache of buf and actionlint | `meta`, `golint` |

Only `deps` saves them, since an incomplete cache would never be replaced. No job waits for it: when the dependencies change, the others start from the previous cache and download what is missing.

Multi-arch images: the build stages of the Go services, web and docs run on the runner's own platform (`--platform=$BUILDPLATFORM`) and Go cross-compiles for the target. Only `vision` is built under QEMU, because its Python and apt packages are installed per architecture. Avoid `RUN` in the final stage of the other images: it runs under emulation (web only has a short one, to update the base and remove npm).

Each image job creates its own BuildKit builder and removes it with its state. A builder shared between jobs would let a pull request plant modules or compiled objects (cache mounts of the Dockerfiles) in the images of a later release. Releases only reuse the registry cache, which only releases write. The Go, pnpm and uv caches of `actions/cache` are never used to build an image, and the Forgejo runner isolates those written by pull requests. Jobs that reach the Docker daemon of the runner still share it: register the runner of the releases separately when outside contributors are allowed to run CI.

`gotest` keeps a build and test cache per module, so Go only reruns the packages whose code, dependencies, environment variables or files changed (`(cached)` in the log). Results are saved when the job passes. Go does not track files outside the module or container images, so a test that depends on them must run with `-count=1`, as `services/mcp` does. Run the workflow manually to rerun every test.

Release publishing needs the secret `PKG_TOKEN`: a Forgejo access token with `write:package` scope, owned by the user who triggers the tag (the default job token cannot push packages).

## `helm`

Runs on changes under `deploy/helm/` or `.forgejo/actions/helm/`, and from `ci` on `v*` tags once the images are published. `lint` runs `deploy/helm/intranet/ci/test.sh`: `helm lint --strict`, `kubeconform` with every values file of that directory, secure defaults, and refusal of unsafe values. Helm 4 is installed by `.forgejo/actions/helm` (from `get.helm.sh`), as the runner images do not ship it. On `v*` tags, `pub` packages the chart with the tag as version and appVersion and uploads it to the Forgejo Helm registry of the owner (`https://git.lemaker.fr/api/packages/<owner>/helm`). Install with `helm repo add intranet https://git.lemaker.fr/api/packages/<owner>/helm`.

## `sec`

Runs by hand only: Actions > sec > Run workflow, on the branch or tag of your choice. Nothing schedules it and a release does not wait for it: **run it on `main` before pushing a `v*` tag**, and regularly in between, since new vulnerabilities appear without any change in the code. `golint` still runs gosec on every change.

SARIF reports are kept as artifacts; Forgejo has no code scanning.

| Job | Tool | Fails on |
| --- | --- | --- |
| `go` | govulncheck per Go module | a vulnerability the code reaches |
| `go` | gosec per Go module | never: `golint` runs it on every change, with the reviewed exceptions |
| `osv` | osv-scanner on every lockfile | never: it also lists vulnerabilities without a fix or out of reach |
| `trivy` | Trivy filesystem scan (lockfiles of web and vision, secrets, misconfigurations) | high or critical, with a fix |
| `img` | Trivy scan of every built image | high or critical, with a fix |
| `semgrep` | Semgrep registry rulesets | errors |
| `leaks` | gitleaks on the full git history | any secret; public development values are listed in `.forgejo/gitleaks.toml` |

## `qa`

Runs by hand only: Actions > qa > Run workflow. It runs the Go, web and Python tests again to measure their coverage (artifacts are not shared with `ci`), then the `sonar` job imports it (`sonar-project.properties`) and waits for the quality gate. It has no coverage threshold of its own: `ci` gates it.

It needs a self-hosted SonarQube. Create a project with key `intranet`, then set the repository variable `SONAR_HOST_URL` and the secret `SONAR_TOKEN`.
The run fails at once without the variable.

## Locally

`make lint`, `make test` and `make security` run the same checks as `ci` and `sec`.
