# Agent instructions

Specs live in `docs/specs/` (start with `project.md`). Read the relevant spec before changing a module.
Answered design questions: `docs/specs/decisions/`.

## Git

- Conventional commits; every commit signed (`git commit -S`).
- **Never add a `Co-Authored-By` trailer or any AI attribution** to commits or PRs.
- Branch prefixes = commit types: `feat/`, `fix/`, `docs/`, `refactor/`, `chore/`, `ci/`, `test/`, `perf/`.
- Never commit directly on `main`.

## Code

- Go 1.27 (main backend language), TypeScript only for the frontend, Python only with a real incentive (`vision`).
- Google style. Doc comments: godoc (Go), TSDoc (TS), Google docstrings (Python). Keep them short.
- Files < 300 lines target, 600 max (generated and config files excluded).
- Code and docs in English; UI and seeded data in French (English translation available).
- Configuration through env vars only. No data on local volumes (DBs and S3 only).
- Every list endpoint paginated (cursor). Every write audited. No PII in audit records.
- IDs: Keycloak ID for users; ULID elsewhere.
- Permissions: declare them in the catalogue, check through `authz`, deny by default.
- Writes never return data that needs a separate read permission (a member's private fields).
- "Own data" access uses `principal.SessionUserID()`; `UserID()` also returns the owner of an API key, so keep it to
  attribute or refuse an action. Lint enforces it: `//nolint:forbidigo // <reason>` only on a reviewed exception.
- Tests: target 85–90% coverage, integration tests with testcontainers.

## Layout

`pkg/` shared Go libs, `services/<name>/` services, `proto/` internal RPC, `web/` frontend,
`docs/` documentation, `docker-compose.yml` local stack.
