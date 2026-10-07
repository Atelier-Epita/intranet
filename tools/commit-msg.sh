#!/bin/sh
# Rejects commit messages that are not conventional commits or carry co-author trailers.
set -eu
msg_file="$1"
subject=$(grep -v '^#' "$msg_file" | head -n 1)
pattern='^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9._/-]+\))?!?: .{1,72}$'
if ! printf '%s' "$subject" | grep -Eq "$pattern"; then
  echo "commit-msg: subject must follow conventional commits, e.g. 'feat(members): add CSV import'" >&2
  exit 1
fi
if grep -qi '^co-authored-by:' "$msg_file"; then
  echo "commit-msg: co-author trailers are not allowed (see docs/specs/git.md)" >&2
  exit 1
fi
