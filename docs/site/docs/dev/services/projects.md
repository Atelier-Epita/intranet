---
title: projects
description: Projects, their status, members and roles, needs, products and costs.
---

# projects

Owns the projects: details, status, members, needs, products to make and costs. The rights inside a project are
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

`GET /v1/projects/{id}` returns `capabilities`, which the web app uses to hide what is not allowed.

## Model

| From | To |
|---|---|
| `draft` | `quoted`, `in_progress`, `cancelled` |
| `quoted` | `draft`, `in_progress`, `cancelled` |
| `in_progress` | `delivered`, `cancelled` |
| `delivered` | `invoiced`, `closed`, `cancelled` |
| `invoiced` | `closed`, `cancelled` |

| Object | Fields |
|---|---|
| Project | Name, description, site (fixed), owner, `customer_id`, `order_id` (fixed), tags |
| Need | `kind`: `material`, `tool`, `consumable`, `product`; `status`: `planned`, `requested`, `ordered`, `available` |
| Product | Quantity to make and done |
| Cost entry | Label, amount in cents (negative for a refund), date |

The total cost adds the manual entries and the stock used, read from inventory with the rights of the caller. When
inventory refuses or is down, that part is marked `available: false`.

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
| out `audit.records.v1` | `projects.project.*`, `need.*`, `product.*`, `cost.*` |
| in `authz.role.v1`, `authz.assignment.v1` | Members |
| in `members.member.v1` | `erased`: removed from members; an owner is marked `owner_erased` |

## Data

Database `projects`: `projects`, `needs`, `products`, `cost_entries`, `project_roles`, `memberships`, `events`,
`outbox`, `locks`. The job `projects-purge` removes a deleted project with its roles; the log is kept.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Creates the roles |
| `INVENTORY_URL` | `http://localhost:8085` | Costs |
| `PROJECTS_PROVISION_INTERVAL` | `30s` | Retry of the roles |
| `PROJECTS_PURGE_DELAY`, `PROJECTS_PURGE_INTERVAL` | `720h`, `1h` | Purge |
