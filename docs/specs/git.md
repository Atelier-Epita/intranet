# Git usage

## Commits

- Conventional commits, every commit signed.
- No co-author trailer (no `Co-Authored-By`).

## Hooks

lefthook runs before each commit (`make hooks` installs it):

- golangci-lint, Biome and ruff on the staged files;
- `tools/commit-msg.sh` on the commit message.

## Branches

The prefix is the commit type: `feat/`, `fix/`, `docs/`, `refactor/`, `chore/`, `ci/`, `test/`, `perf/`.
