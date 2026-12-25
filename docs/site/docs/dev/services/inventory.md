---
title: inventory
description: Items, consumables and stock, locations, maintenance, issues and labels.
---

# inventory

Owns everything physical: tools, machines, consumables, their locations, maintenance, issues and labels. It also
owns the **status of an item**: borrowing only publishes events that inventory applies. Training requirements are
indicative.

OpenAPI: [inventory](/dev/api/inventory). CSV: [inventory](../csv-formats.md#inventory).

## Permissions

Checked on the item with its site and project. Lists are filtered by the same permission.

| Action | Permission |
|---|---|
| Read items, history, stock, reservations, plans, tasks, issues, labels, project costs, site settings; scan a code; export | `inventory.item.read` |
| Include deleted items | `inventory.item.read_all` (elevated) |
| Create, import; move to another site | `inventory.item.create` |
| Edit, change status, move, change the site settings | `inventory.item.update` |
| Delete, restore; delete at once in admin mode (`?force=true`) | `inventory.item.delete` |
| Stock movement | `inventory.stock.adjust` |
| Reserve, release, consume stock | `inventory.stock.reserve` |
| Print a label | `inventory.label.print` |
| Read locations and their types | `inventory.location.read` |
| Create, change or move, delete a location | `inventory.location.create`, `update`, `delete` |
| Location types | `inventory.location.update` |
| Maintenance plans, complete a task | `inventory.maintenance.manage` |
| Report an issue | `inventory.issue.report` |
| Handle an issue, change its status | `inventory.issue.handle`; the reporter edits their own issue |
| Own actions and reported issues (`/v1/inventory/me/activity`, `/me/issues`) | Signed-in user, never an API key. No cost, reason nor reference |

A change that gives an item, or the cost of a stock movement, to another project needs the same permission on the
new project. Taking an item out of its project needs it on the site. Bulk actions take up to 500 items and check each
one.

Reading an item does not show everything. These fields are left out of every answer and export, writes included,
without the permission on the item:

| Fields | Permission |
|---|---|
| `purchase`, `unit_cost`, `cost` of the lines of a project cost (its total stays) | `inventory.item.read_cost` or `inventory.item.update` |
| `reservations`; `reference` and `reason` of the stock movements | `inventory.stock.adjust` or `inventory.stock.reserve` |

`quantity` and `reserved` are always shown.

## Model

| Object | Rules |
|---|---|
| Item | `kind`: `tool`, `machine` or `consumable`. Status: `available`, `borrowed`, `in_maintenance`, `out_of_service`, `lost` |
| Consumable | Unit, quantity, low stock threshold, unit cost |
| Movement | `in`, `out` or `adjust`. Only `adjust` may go under what is held |
| Reservation | Holds a quantity under a key of the caller; at most 200 per item. Consuming it writes an `out` movement |
| Low stock | One event per crossing of the threshold, when the site has enabled alerts |
| Location | Tree per site with configurable types; an item can be at any level |
| Maintenance plan | Every N days or N uses; a job opens one task at a time |
| Issue | `open`, `in_progress`, `resolved`. Create it, upload its photos, then add them to it |

- Project cost: sum of the `out` movements × unit cost.
- A purchase receipt updates the unit cost as a weighted average.
- Pickers use `sort=recent_usage`: last use first, with its own cursor.
- A deleted item is purged after `INVENTORY_PURGE_DELAY`; its issues are kept.

## Labels

A code is `A-` and 8 characters; the QR code holds `INVENTORY_PUBLIC_URL/q/<code>`. Printing publishes an event for
[devices](./devices.md).

| Template | Size | Content |
|---|---|---|
| `mini` | 20 × 20 mm | QR and code |
| `small` | 40 × 20 mm | Adds the name and logo |
| `medium` (default) | 62 × 29 mm | Adds the site and location |
| `large` | 90 × 50 mm | Adds the category, brand, model and serial |

Text is fitted to the label, the code is never shortened. A QR code whose modules would be under 0.3 mm is refused
(422 `label_too_small`).

## Events and audit

| Topic | Content |
|---|---|
| out `inventory.*.v1` | Items, stock, locations, maintenance, issues, labels |
| out `audit.records.v1` | Every write and export |
| in `borrowing.sheet.v1` | `checked_out`: borrowed, one more use; `items_returned`: available |
| in `finance.purchase.v1` | `received`: one `in` movement per line and receipt |

Moving or renaming a location publishes one event per descendant, so that [search](./search.md) refreshes their
paths.

## Data

Database `inventory`: `items`, `locations`, `location_types`, `site_settings`, `maintenance_plans`, `issues`,
`events`, `outbox`, `locks`. Search uses normalised terms stored with each document.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `INVENTORY_PUBLIC_URL` | `https://atelier-maker.fr` | Base of the QR codes |
| `INVENTORY_SITES` | `paris,strasbourg` | Sites that get the default location types |
| `INVENTORY_PURGE_DELAY`, `INVENTORY_PURGE_INTERVAL` | `24h`, `1h` | Purge |
| `INVENTORY_MAINTENANCE_INTERVAL` | `15m` | Creation of maintenance tasks |
| `INVENTORY_CUSTODY_TOPIC` | `borrowing.sheet.v1` | Borrowing events |
| `INVENTORY_PURCHASE_TOPIC` | `finance.purchase.v1` | Purchase events |
