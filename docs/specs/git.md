# Git usage

This project uses git as its version manager.

## Commit guideline

- No co-author trailer (no `Co-Authored-By`) on commits.
- Commit messages follow conventional commits.
- Every commit must be signed.

## Pre-commit

lefthook runs before each commit:
- linters (golangci-lint, eslint/biome, ruff) on staged files
- commitlint on the commit message

## Branch

Branch prefixes are the conventional commit types:

`feat/xxx`, `fix/xxx`, `docs/xxx`, `refactor/xxx`, `chore/xxx`, `ci/xxx`, `test/xxx`, `perf/xxx`
