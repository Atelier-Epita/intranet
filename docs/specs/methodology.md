# Methodology

The following document describes the methodology to use and follow when building the app.

## Architecture style

- CQRS with **lightweight event sourcing** (details in [architecture](./architecture.md)).
- Every action is logged in immudb as audit logs: all writes, sensitive reads (ID documents, finance) and all API key calls.
- MongoDB is the main database (replica set, also needed for transactions).
- Valkey is mainly used to make authentication / authorization faster (also rate limiting and caches).
- A failing feature or service must not put the whole application in jeopardy (graceful degradation, timeouts, circuit breaking).
- Services integrate seamlessly with each other when it makes sense.
- New modules must be easy to integrate with the rest of the application.

## Identity

- The Keycloak generated ID is the primary key of a user. Every user info can change without creating inconsistencies (except its ID).
- Keycloak is the source of truth for users; use as many Keycloak features as possible.
- Non-members (borrowers) are `ExternalPerson` entities with their own UUID, linkable later to a user.

## Data management

- Pagination for every list request (cursor-based).
- Bulk management for most types: mass edit, deletion, creation, CSV import/export.
- Soft delete by default, hard delete after a configurable delay, "force delete" option.
- No data stored on pod local volumes: only databases and S3.

## Security

You must follow best practices in terms of security and minimize failure points especially private data exposure.
Standard automated security tests run when a new version is ready (see [techno](./techno.md)).
Details in [security](./security.md).

## Regulation

- GDPR and other European regulations (WCAG 2.2 AA accessibility target, French invoicing law).
- Under GDPR a user may remove their account; audit logs are kept anyway (see [security](./security.md)).

## Testing

- Coverage target 85–90%.
- Unit tests and integration tests (testcontainers).
- API backward compatibility checks on OpenAPI specs.
- Queries must stay optimised (indexes for every query path, explain plans reviewed). No load testing.
