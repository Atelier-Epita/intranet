#!/bin/sh
# Lints the Go modules containing the given files.
set -eu
dirs=$(for f in "$@"; do d=$(dirname "$f"); while [ "$d" != "." ] && [ ! -f "$d/go.mod" ]; do d=$(dirname "$d"); done; echo "$d"; done | sort -u)
for d in $dirs; do
  [ "$d" = "." ] && continue
  (cd "$d" && go tool golangci-lint run --config "$(git rev-parse --show-toplevel)/.golangci.yml" ./...)
done
