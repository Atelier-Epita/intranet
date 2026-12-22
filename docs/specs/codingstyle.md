# Coding style

The project follows the Google style guides (Go, TypeScript, Python). Code, its comments and the technical
documentation are in English; the user guide is in French.

## Documentation

All documentation lives in `docs/`. Rules for every page:

- Short: say each thing once, in the page that owns it, and link to it from elsewhere.
- Simple words, short sentences, tables for reference data. No history, no delivery status.
- No example sections. Keep a command or a file only when the reader has to copy it.

### User guide (French)

- One quick start.
- One short page per module: what it is for, how to do each task, who can do it.
- Reference tables: permissions, CSV formats, glossary.

### Developer guide (English)

- Quick start, technologies, project structure, architecture, import formats.
- API pages generated from OpenAPI, with the difference between public, authenticated and admin endpoints.
- One page per service, with the same sections: role and limits, permissions, rules, events, data, configuration.

| Fact | Its page |
|---|---|
| Routes and payloads | `services/<name>/openapi.yaml` |
| Permissions and their flags | `pkg/catalog/permissions.go` |
| Permission needed by an action, env vars, collections | `docs/site/docs/dev/services/<name>.md` |
| List of services, ports, dependencies | `docs/site/docs/dev/services/index.md` |
| Topics and consumers | `docs/site/docs/dev/architecture/kafka.md` |
| Versions | [techno](./techno.md) |

A README only says how to run the project or the package.

## Code documentation

Strictly what is needed: godoc (Go), TSDoc (TypeScript), Google docstrings (Python).

## Size

No bloat. Files stay under 300 lines when possible and never exceed 600. Generated files (protobuf, mocks, OpenAPI
clients) and configuration files are excluded.
