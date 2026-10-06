# Coding Style

This project follows Google coding style guidelines (Go, TypeScript, Python).

Documentation is located in the "docs/" folder (will be moved to its own repository later).

Code and its documentation must be in english.

## User documentation

You must generate a documentation that explains how to use each module with multiple
levels of depth, all the functionalities and their links with each other must be documented.

Also include a quick start guide, examples and a lower depth documentation that can be
more easily understood by the final user and help them understand the structure and how-tos of the app.

The README should be kept short, mostly used as a quickstart guide to run the app.

## Development documentation

The Docusaurus site must contain a developer guide, including but not limited to:
- Quick start development guide
- Technologies list
- API (distinction between unsecured / authenticated / admin APIs), generated from OpenAPI
- Project structure (services and dependencies between services)
- Per service
  - Service role and limits within the project
  - Dependencies with libs and other services
  - Service IO (Kafka messages or API)
  - Database structure
- Import formats (CSV)

## Code documentation

Keep in-code documentation to the strict necessary, concise.

- Go: godoc comments
- TypeScript: TSDoc
- Python: Google style docstrings

## Bloating

Code must not be bloated and kept short.
Files must be under 600 lines and should be kept under 300 lines.
Generated files (protobuf, mocks, OpenAPI clients) and configuration files are excluded.
