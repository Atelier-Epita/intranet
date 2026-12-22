---
title: Contributing
description: Git rules, hooks, code rules, tests and the steps to add a service.
---

# Contributing

Read the specification of a module in `docs/specs/` before changing it.

## Git

- Conventional commits: `type(scope): subject`, up to 72 characters. Every commit is signed (`git commit -S`).
- No `Co-Authored-By` trailer and no AI attribution.
- Branches are named after the commit type (`feat/…`, `fix/…`). Never commit on `main`.

`make hooks` installs the lefthook hooks: linters on the staged files (golangci-lint, Biome, ruff), then
`tools/commit-msg.sh` on the message.

## Code

- Google style, short doc comments (godoc, TSDoc, Google docstrings).
- Files under 300 lines, 600 at most, generated and configuration files excluded.
- **Everything that is not displayed is in English**: URLs, parameters, JSON fields, enum values, event types,
  error codes, seeded identifiers. French appears only through i18n or as stored display labels (role names,
  status labels). Numbers of legal documents (`F-PARIS-2026-0001`) are content and stay as they are.
- Configuration through env vars; no data on local volumes.
- Every list is paginated, every write is audited, and audit records hold identifiers only.
- Personal data in events is sealed with `pkg/cryptox`.
- Declare a permission in `pkg/catalog/permissions.go`, check it through `pkg/authzclient`, deny by default.
- Rights on "own data" use `principal.SessionUserID()`, never `UserID()`, which also returns the owner of an API
  key. The linter enforces it.
- A write never returns data that needs a separate read permission.

## Tests

Unit tests with fakes, integration tests with testcontainers, coverage of 85–90 %. Run `make lint` and
`make test` before a pull request. The CI is described in `docs/dev/ci.md`.

## Adding a service

1. Create `services/<name>/` with its `go.mod`, add it to `go.work`, and start it with `pkg/service`.
2. Declare its permissions in `pkg/catalog/permissions.go`.
3. Write `openapi.yaml`, add the service to `docs/site/api-services.ts` and run `go generate` in `services/mcp`.
4. Add its route to the gateway defaults and to `GATEWAY_ROUTES` in `docker-compose.yml`, then the service
   itself in the `apps` profile and in the Helm chart.
5. Document it: one page in `docs/site/docs/dev/services/`, its row in the
   [service list](./services/index.md) and in the [Kafka topics](./architecture/kafka.md), and its page in the
   French user guide.

## Documentation

`pnpm typecheck` and `pnpm build` in `docs/site` must pass; a broken link or anchor fails the build. The user
guide is in French, the developer guide in English.
