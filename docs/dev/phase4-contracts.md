# Phase 4–7 service contracts

Extends [phase 1](./phase1-contracts.md) and [phase 2–3](./phase2-contracts.md) contracts.

## Ports (local)

| Service       | HTTP | Metrics |
|---------------|------|---------|
| projects      | 8088 | 9188    |
| notifications | 8089 | 9189    |
| finance       | 8091 | 9191    |
| bank-sync     | 8092 | 9192    |
| search        | 8093 | 9193    |
| devices       | 8094 | 9194    |

Internal endpoints (`/internal/v1/...`) are never routed by the gateway.

## Projects service

Most interactions are oriented around projects (features.md "Project management").

- Project aggregate (event sourced): name, description, site_id, owner_id (creator), status
  `brouillon → devis → en_cours → livre → facture → clos` (transitions validated, `annule` from any non-final
  state), customer_id optional (finance, ID only), tags, created_at.
- Membership and rights live in authz as project roles. On creation the projects service (service principal
  signed with `PRINCIPAL_SIGNING_KEY`) creates two project roles through the authz REST API:
  `Responsable` (every `catalog.Project` permission) and `Participant` (read, needs, products, files read/write,
  events create, issue report, purchase request), and assigns the owner to `Responsable`.
  The project document keeps a denormalised `member_ids` list (kept in sync on every assignment the projects
  service makes, and from `authz.assignment.v1` events for project roles) to list "my projects".
- Needs: `{id, kind: materiau|outil|consommable|produit, description, quantity, unit, item_id?, status:
  a_prevoir|demande|commande|disponible, purchase_request_id?}`.
- Products to make: `{id, name, quantity, done_quantity, notes}`.
- Manual cost entries: `{id, label, amount_cents, currency EUR, date}`; costs endpoint aggregates manual
  entries + inventory consumption (`GET /v1/inventory/projects/:id/costs`, forwarded principal) + finance
  purchases later (extension point).
- Files through the files service with owner `atl:projects:<site>:project/<id>` (derived permissions
  `projects.file.read/write`).
- Links: events (`GET /v1/events/occurrences?project=`), inventory items (`project_id`), borrowing sheets.
- Lists filtered with authz Lookup scope (`projects.project.read`) + `mine` (member_ids); admin mode with
  `projects.project.read_all` lists everything.
- ARNs: `atl:projects:<site>:project/<id>` (+ sub-resources `need/<id>`, `product/<id>`, `cost/<id>`).
- Events: `projects.project.v1` (created, updated, status_changed, member_added, member_removed, deleted).
- Erasure: consume `members.member.erased` → remove from member_ids (authz already removes assignments).
