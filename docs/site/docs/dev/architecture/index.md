---
title: Architecture overview
sidebar_label: Overview
description: Overall shape of the system and the principles every service follows.
---

# Architecture overview

Every service owns its database, keeps no local state and scales horizontally. Clients only reach the gateway
(and the `mcp` server, which calls the gateway). Services talk through HTTP and ConnectRPC when they need an
answer, and through Kafka otherwise.

```mermaid
flowchart TB
  browser[Browser, web SSR] -->|session cookie| gw[gateway]
  script[Scripts, devices] -->|API key| gw
  ai[AI assistants] --> mcp --> gw
  gw -->|OIDC| kc[(Keycloak)]
  gw --> valkey[(Valkey)]
  gw -->|/v1/*, signed principal| svc[Go services]
  svc -->|permission checks| authz
  gw --> authz
  authz --> permify[(Permify)]
  svc --> mongo[(MongoDB)]
  svc --> s3[(S3)]
  svc -->|HTTP| vision
  svc ==>|outbox| kafka[[Kafka]] ==> svc
  kafka ==> audit --> immudb[(immudb)]
```

The [service list](../services/index.md) gives the role, ports and dependencies of each service.

## Principles

- **Deny by default**: permissions are declared in `pkg/catalog` and decided by [authz](./authorization.md).
- **Every write is audited**, and so are sensitive reads and API key calls. Records hold identifiers only.
- **No clear personal data in Kafka**: it is [sealed per person](./encryption.md).
- **Graceful degradation**: rate limits and caches fail open, the gateway buffers its events, OIDC discovery is
  lazy, a list from an unavailable service does not break the page of another.
- **Configuration through env vars**, data in databases and S3 only.
