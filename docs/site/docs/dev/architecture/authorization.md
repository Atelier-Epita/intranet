---
title: Authorization model
sidebar_label: Authorization
description: Permissions, ARNs, roles, grant levels, how a decision is taken and how to use it from a service.
---

# Authorization model

Allow only, deny by default. [authz](../services/authz.md) takes every decision; its MongoDB is the source of
truth and Permify evaluates the relationships.

| Term | Meaning |
|---|---|
| Permission | `<service>.<resource>.<action>`, declared in `pkg/catalog/permissions.go`, with a scope (`global` or `project`) |
| Elevated | Only counts in admin mode |
| Sensitive | Needs a recent [step-up](./identity.md#step-up) |
| ARN | `atl:<service>:<site or *>:<type>/<id>[/<type>/<id>…][/*]` |
| Role | Global or project-scoped set of grants |
| Grant | A permission on an ARN pattern |
| Assignment | Role given to a user or an API key, by hand or from Keycloak |
| Default role | Role every user holds (`DEFAULT_ROLE_FOR_USERS`) |

## Grant levels

| Level | Pattern |
|---|---|
| Organization | `atl:<service>:*:<type>/*` |
| Site | `atl:<service>:<site>:<type>/*` |
| Project | `atl:projects:<site>:project/<id>/*` |
| Resource | `atl:<service>:<site>:<type>/<id>` |

A grant applies to everything below it: organization, site, project, resource. Project roles only hold project
permissions on their own project.

A check names the resource and its parents (site, project). authz does not trust the project of a caller: it uses
the site recorded when the project was created, and a project only gives rights on resources of its own site.

## Decision

```mermaid
flowchart TD
  A[Check] --> B{in the catalogue?}
  B -- no --> X1[UNKNOWN_PERMISSION]
  B -- yes --> C{caller}
  C -- service --> OK[ALLOWED]
  C -- anonymous --> D[DENIED]
  C -- user --> E[grants of the user and the default role]
  C -- API key --> F[grants of the key, and of its owner when it is a user]
  E & F --> G{granted?}
  G -- no --> D
  G -- yes --> H{elevated without admin mode?}
  H -- yes --> X2[ADMIN_MODE_REQUIRED]
  H -- no --> I{sensitive without step-up?}
  I -- yes --> X3[STEP_UP_REQUIRED]
  I -- no --> OK
```

The refusals are 403 answers with the code `forbidden`, `admin_mode_required` or `step_up_required`.

## From a service

| Need | Call of `authzclient` |
|---|---|
| Allow one action on one resource | `Check(ctx, permission, arn, parents...)`: `nil`, or a problem for `httpx.Fail` |
| Filter a list | `Lookup(ctx, permission)`: a `Scope` with `All`, `Sites`, `Projects`, `IDs` |
| Decide many actions at once | `CheckMany` |

The other helpers are in the [RPC page](../api/rpc-authz.md#client).
