---
title: search
description: Search bar — OpenSearch index of every module, filtered by the rights of the caller.
---

# search

Backend of the search bar. It keeps one small document per resource in OpenSearch and answers queries that tolerate
typing errors, filtered by the rights of the caller. The search fields inside a module use the list of that module.

OpenAPI: [search](/dev/api/search).

## Permissions

`GET /v1/search` needs a signed-in user or a key; `POST /v1/search/reindex` needs `settings.organization.update`.

| Type | Visible when | Content |
|---|---|---|
| `member` | Any user; a key needs `members.member.read` | Display name only |
| `item`, `location` | `inventory.item.read`, `inventory.location.read` | Name, code, category, path |
| `event` | Same rule as [events](./events.md#visibility) | Title, place |
| `project` | Member, `projects.project.read` or `read_all` | Name, description |
| `sheet` | Borrower, creator, `borrowing.sheet.read` or `read_all` | Purpose, member who borrows |
| `customer`, `supplier` | `finance.customer.read`, `finance.supplier.read` | Name and account code |
| `quote`, `invoice` | `finance.quote.read`, `finance.invoice.read` | Number, subject |
| `purchase` | Requester, or `finance.purchase.read` | Title |

External borrowers and individual customers are never indexed by name. The `read_all` rights need the admin mode.

## Query

| Parameter | Rule |
|---|---|
| `q` | 2 to 200 characters. Prefix on the last word, typing errors, and exact codes first (`A-7K3QZ0MD`, `F-PARIS-2026-0001`) |
| `types` | List, all by default |
| `limit`, `cursor` | 10 by default, 20 at most |

## Indexing

- For each event, the service reads the resource again as a service and writes or deletes its document. An old event
  never overwrites newer data.
- `members.member.erased` deletes the document of the member and removes their ID from the others.
- A reindex runs when the index is new or on request: it lists every resource, then deletes what it did not see. A
  type whose service is down is reported in `failed_types` and kept.

## Data

OpenSearch index `SEARCH_INDEX`; MongoDB `search`: `jobs`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Reads the resources |
| `OPENSEARCH_URL`, `SEARCH_INDEX` | `http://localhost:9200`, `atelier-search` | OpenSearch |
| `MEMBERS_URL`, `INVENTORY_URL`, `EVENTS_URL`, `PROJECTS_URL`, `BORROWING_URL`, `FINANCE_URL` | localhost ports | Services |
| `REINDEX_CHECK_INTERVAL` | `30s` | Reindex job |
| `FETCH_TIMEOUT` | `10s` | Calls to the services |

The integration tests start an OpenSearch container, or use `OPENSEARCH_TEST_URL`.
