---
title: Developer guide
description: Entry point of the developer documentation of Atelier Intranet.
slug: /dev
---

# Developer guide

Atelier Intranet is the ERP of L'Atelier: Go microservices, one Python service (`vision`) and a TypeScript
web app in one repository. The binding specifications are in `docs/specs/` (start with `project.md`), the
answered design questions in `docs/specs/decisions/`.

| Page | Content |
|---|---|
| [Quick start](./quick-start.md) | Run the stack, compose profiles, ports, make targets, common env vars |
| [Project structure](./project-structure.md) | Repository and service layout, conventions |
| [Architecture](./architecture/index.md) | Communication, CQRS, Kafka, identity, authorization, encryption, observability |
| [Services](./services/index.md) | Role, permissions, events, data and configuration of every service |
| [API reference](./api/index.md) | OpenAPI of every service, access levels, internal RPC |
| [CSV formats](./csv-formats.md) | Import and export files |
| [Shared libraries](./libraries.md) | What each `pkg/` package is for |
| [Technologies](./technologies.md) | Stack and main libraries |
| [Contributing](./contributing.md) | Git rules, hooks, code rules, adding a service |
