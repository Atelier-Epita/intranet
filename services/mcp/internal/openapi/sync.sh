#!/bin/sh
# Copies the public OpenAPI specs embedded by the MCP catalog (run through go generate).
set -eu
rm -f gen/*.yaml
for f in ../../../*/openapi.yaml; do
	s=$(basename "$(dirname "$f")")
	case "$s" in gateway | mcp) continue ;; esac
	cp "$f" "gen/$s.yaml"
done
