---
title: projects
description: Projects, their modules and presets, members and roles, needs, costs, and the production of sales.
---

# projects

Owns the projects: details, status, modules, members, needs, products to make, costs and the production of what
[sales](./sales.md) sold. The rights inside a project are
project roles kept in [authz](./authz.md), where they are managed too. Files, events, items and sheets live in their
own services and only hold the project ID.

OpenAPI: [projects](/dev/api/projects).

## Permissions

| Action | Rule |
|---|---|
| Read a project and its content | Member, `projects.project.read`, or `projects.project.read_all` (elevated); otherwise 404 |
| Create | `projects.project.create` |
| Edit, change status, manual costs, retry the roles | Owner or `projects.project.update` |
| Delete | Owner or `projects.project.delete` |
| Edit needs and products | Member or `projects.project.update` |
| Files | Owner and members read, owner writes; `projects.file.read`, `projects.file.write` |
| List the presets | Signed-in user |
| Read one preset, create, change, delete | `projects.preset.manage` (global) |
| Read items, tasks, designs, history, progress | `projects.item.read` |
| Update from the order | `projects.item.update`, and `sales.order.read` checked by sales |
| Tasks assigned to oneself (`/v1/projects/me/tasks`) | Signed-in user, never an API key; without their text |
| Notes, groups, designs | `projects.item.update` |
| Tasks, status of items | `projects.item.update_task` |
| Report a failure | `projects.item.report_failure`; the purchase need also needs the right to edit needs |
| Print labels | `projects.item.print` |

The `projects.item.*` permissions are checked on the item with its project and site. The owner has them all.

`GET /v1/projects/{id}` returns `capabilities`, which the web app uses to hide what is not allowed.

## Model

| From | To |
|---|---|
| `draft` | `quoted`, `in_progress`, `cancelled` |
| `quoted` | `draft`, `in_progress`, `cancelled` |
| `in_progress` | `delivered`, `cancelled` |
| `delivered` | `invoiced`, `closed`, `cancelled` |
| `invoiced` | `closed`, `cancelled` |

A project starts as `draft`, or `in_progress` when it comes from an order.

| Object | Fields |
|---|---|
| Project | Name, description, site (fixed), owner, `customer_id`, `order_id` (fixed), tags |
| Need | `kind`: `material`, `tool`, `consumable`, `product`; `status`: `planned`, `requested`, `ordered`, `available` |
| Product | Quantity to make and done |
| Cost entry | Label, amount in cents (negative for a refund), date |

The total cost adds the manual entries and the stock used, read from inventory with the rights of the caller. When
inventory refuses or is down, that part is marked `available: false`. The cost of each line needs the right to see the
[unit cost](./inventory.md#permissions).

## Modules and presets

A project shows the modules of its ordered list `modules`: `needs`, `products`, `costs`, `treasury`, `files`, `events`,
`inventory`, `production`. Overview, members and keys are always there. Hiding a module keeps its data. A project
stored without the field shows everything, `production` only when it comes from an order.

A **preset** gives a new project its modules, the one it opens on, tags and first needs. Changing it does not change
existing projects.

- Without `preset_id` nor `modules`, a new project takes the default preset of its purpose: `sales` with an
  `order_id`, `general` otherwise.
- Each purpose has one default. It cannot be deleted (409 `default_preset`), only replaced by another one.
- At most 100 presets, with 50 needs each. The first ones are seeded once; deleted ones do not come back.

| Seeded preset | Purpose | Modules |
|---|---|---|
| Projet d'atelier (default) | `general` | needs, files, costs |
| Événement | `general` | needs, events, files, inventory |
| Projet complet | `general` | Every module except production |
| Vente (default) | `sales` | production (opened first), files, needs, costs, treasury |

## Production

The project is the source of truth of the completion of an order. `POST /v1/projects/{id}/production/sync` reads the
plan of the order and creates the items.

| Object | Rules |
|---|---|
| Item | `unit`: one per unit sold. `option`: one per option of each unit, attached by `host_id`. `group`: units under one code. At most 1000 units per line and 10 000 items per order. Code `P-` and 8 characters, resolved by `/q/<code>` |
| Status | `todo`, `waiting`, `in_progress`, `done`, `failed`, `cancelled`. It follows the tasks of the item; setting it moves them. `overall` also counts the options: `done` when all are |
| Waiting | Reason `delivery`, `customer` or `other`, with a note; ends when work starts |
| Task | From the product, `per_unit` or `per_order`: `todo`, `in_progress`, `done`, `skipped`, `failed`. A task of a group can be applied to all its units |
| Failure | The item keeps its history and a replacement takes its place, with its tasks and options to do again and, on request, a project need. Failing an option only replaces the option |
| Design | Attaches a file to the order, a line, chosen items, or a mapping of codes |
| History | Append-only |

- **First update**: nothing about the order is stored or shown before a caller who may read it asks for it.
- **Update**: when the order changes, `outdated` is true until the next sync. It adds the missing items and updates those
  not done.
  - Quantity lowered: the done items keep their place first, then the started ones. Of the others, those nobody started
    are cancelled, the rest is kept with `surplus: true`.
  - Another product on a line: the old items are cancelled or become `surplus` the same way, and new ones are created.
  - Tasks of the order no longer asked are removed when nobody started them.
- **Surplus**: these items still count in the progress. A failed one gets no replacement.
- **Totals**: `blocked` counts the failures without replacement, `open_tasks` the unfinished tasks of the order and of
  the groups. Everything is made at 100 % with both at 0.
- **Lock**: the production of a closed or cancelled order is read-only (409 `order_locked`).
- **Labels**: up to 200 per request; by default the groups and the units outside a group. Units with options get the
  `checklist` format (62 × 100 mm), which lists each option with its text and a box for its state. The other formats are
  those of [inventory](./inventory.md).

### Import from sales

The job `projects-production-import` copies once the production that `sales` used to own, with its IDs and codes, so
printed labels keep working. Until it ends, the production of older projects can be read but not changed
(503 `production_importing`). When the order was amended without updating its items, the project is
shown `outdated`.

## Roles and members

On creation the service creates two roles in authz and gives the first one to the owner:

| Role | Grants on the project |
|---|---|
| Responsable | Every project permission |
| Participant | Reads the project and its files, adds files, creates events, reports issues, requests purchases, works on production items |

If authz is down, the project is saved with `roles.state = pending` and the job `projects-provision` retries.
`member_ids` follows the assignments of the project roles, through Kafka.

## Events and audit

| Topic | Content |
|---|---|
| out `projects.project.v1` | `created`, `updated`, `status_changed`, `member_added`, `member_removed`, `deleted` |
| out `projects.preset.v1` | `created`, `updated`, `deleted` |
| out `projects.item.v1` | `created`, `updated`, `status_changed`, `synced`, `grouped`, `ungrouped`, `failed` |
| out `projects.task.v1` | `created`, `updated`, `status_changed` |
| out `projects.design.v1` | `attached`, `rescoped`, `removed` |
| out `projects.label.v1` | `print_requested`, consumed by [devices](./devices.md) |
| out `projects.production.v1` | `updated`: totals (with `blocked` and `open_tasks`) and progress per order line after every change, with a growing `sequence`; consumed by [sales](./sales.md) |
| out `audit.records.v1` | `projects.project.*`, `need.*`, `product.*`, `cost.*`, `preset.*`, `item.*`, `task.*`, `design.*`, `production.*` |
| in `authz.role.v1`, `authz.assignment.v1` | Members |
| in `sales.order.v1` | Status and revision of the order |
| in `members.member.v1` | `erased`: removed from members; an owner is marked `owner_erased` |

## Data

Database `projects`: `projects`, `project_presets`, `needs`, `products`, `cost_entries`, `project_roles`, `memberships`,
`production` (order and lines of each project), `production_items`, `production_tasks`, `production_events`,
`production_designs`, `markers` (seed and import done), `events`, `outbox`, `locks`. The API keys of a
project are revoked when it is deleted, by the job `projects-keys` if authz does not answer, and again when the job
`projects-purge` removes it with its roles and production; the log is kept.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Creates the roles |
| `INVENTORY_URL` | `http://localhost:8085` | Costs |
| `SALES_URL` | `http://localhost:8095` | Plan of the orders, import |
| `PROJECTS_PUBLIC_URL` | `https://atelier-maker.fr` | Base of the QR codes |
| `PROJECTS_IMPORT_INTERVAL` | `1m` | Retry of the import from sales |
| `PROJECTS_PROVISION_INTERVAL` | `30s` | Retry of the roles, and of the revocation of keys |
| `PROJECTS_PURGE_DELAY`, `PROJECTS_PURGE_INTERVAL` | `720h`, `1h` | Purge |
