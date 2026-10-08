---
title: Developer guide
description: Entry point of the developer documentation of Atelier Intranet.
slug: /dev
---

# Developer guide

Atelier Intranet is a Go microservice monorepo (plus one Python service and a TypeScript frontend) that
implements the ERP of L'Atelier. Developer documentation is written in English; the binding specifications
live in `docs/specs/` (start with `project.md`) and answered design questions in `docs/specs/decisions/`.

| Start here | |
|---|---|
| [Quick start](./quick-start.md) | Requirements, make targets, compose profiles, running services, dev login |
| [Technologies](./technologies.md) | Stack and pinned versions |
| [Project structure](./project-structure.md) | Repository layout and dependencies between services |
| [Architecture](./architecture/index.md) | Services, communication, CQRS, Kafka, identity, authorization, encryption |
| [Services](./services/index.md) | Role, dependencies, IO, database and configuration of every service |
| [Shared libraries](./libraries.md) | `pkg/*` reference |
| [API reference](./api/index.md) | OpenAPI of every service, access levels, internal RPC |
| [CSV formats](./csv-formats.md) | Import/export formats |
| [Contributing](./contributing.md) | Git rules, hooks, coding style |

## Delivery status

| Phase | Scope | Status |
|---|---|---|
| 1 | gateway, authz, members, audit, shared libs, local stack, web shell | Implemented |
| 2 | files, inventory, borrowing (+ vision) | vision, files and inventory implemented; borrowing in progress |
| 3 | events | Implemented |
| 4–7 | projects, finance + bank-sync, devices, search + notifications | projects, finance, bank-sync and notifications implemented; others not started |
