---
title: sales
description: Sales catalogue — categories and attribute schemas, products with variants, bundles and task templates, assets.
---

# sales

**Status**: in progress (`services/sales`, specs: `docs/specs/sales.md`). Delivery step 1 is implemented: service
skeleton, catalogue, attribute schemas and assets. Orders, promotions, quote and invoice generation (step 2),
production items (step 3), rework and purchasing trace (step 4) and dashboards (step 5) follow. Runs in the `apps`
profile of `docker-compose.yml` on port 8095 and is reached through the gateway route `/v1/sales`. Web screens:
`/app/sales` (products, with the form, variants, bundle contents, task templates, files, bulk actions and CSV
import / export) and `/app/sales/categories` (attribute schema editor); code in `web/src/features/sales`.

**Role**: the generic catalogue of what the makerspace sells (embroidered clothing, 3D-printed parts, designs,
services). Nothing is clothing-specific: each category declares typed attributes, products carry default values,
variants and files. The catalogue is the entry point of the sales flow `catalogue → order → quote / invoice /
project`.

**Limits**: no stock (supplier and inventory links are references, checked for format only); files are stored by
[files](./files.md); prices are not computed here beyond the variant price delta.

## Model

- **Category**: `name` (unique, case and accent insensitive), `description`, `attributes` (≤ 30), versioned, soft
  delete. An **attribute** has a `key` (`[a-z][a-z0-9_]{0,39}`), a `label`, a `type` (`text`, `number`, `enum`,
  `bool`, `date`), `required` and `options` (enum only). Values are strings: number with a dot, `true` / `false`,
  `YYYY-MM-DD`, or one of the options.
- **Product**: `sku` (upper-cased, unique with the variant SKUs among live products), `name`, `description`,
  `kind` (`good` \| `service` \| `design`), `unit`, `price_cents`, `vat_rate_bp` (finance rates), optional
  `cost_cents`, `active`, `category_id`, `supplier_id` + `supplier_ref` (resold items), `inventory_item_id`,
  `attributes` (default values, incomplete allowed: required attributes are enforced on order lines),
  `variant_axes` (≤ 3 schema keys, not also in `attributes`), `variants` (≤ 200: `sku`, one value per axis,
  `price_delta_cents`, `inventory_item_id`, `active`; unique combinations), `components` (bundle, ≤ 20:
  `product_id`, optional `variant_sku`, `quantity`), `tasks` (task templates: `name`, `mode` `per_order` \|
  `per_unit`, `description`).
- **Bundle rules**: components are live, non-bundle products (no nesting); a bundle has no variants; a component
  cannot become a bundle (`used_in_bundle`); a product in a live bundle cannot be deleted (`product_in_bundle`). At
  order creation (step 2) each component becomes its own order line at its own price.
- **Schema changes**: updating a category re-validates its live products (up to 2000) and refuses a change that
  would make one invalid (409 `schema_breaks_products`, the SKUs are listed). A category used by live products
  cannot be deleted (409 `category_in_use`).
- **Asset**: link from a product to a file of the files service: `file_id`, `name`, `role` (`design`,
  `quote_text`, `reference`, `other`), `scope` (`order`, `line`, `unit`; the default scope given on order lines),
  `notes`; ≤ 100 per product. Deleting an asset only removes the link. The web app uploads the file with the
  product ARN as owner (`files` then checks `sales.product.update`), then creates the asset; embroidery
  (`dst`, `pes`, `jef`, `exp`) and 3D (`stl`, `obj`, `3mf`, `step`) formats are accepted.
- **Search**: normalised token index (`search_terms`) on the name, SKUs and supplier reference; `q` requires every
  word to prefix-match a term.

Documents are plain versioned documents (no event store): every write runs in one MongoDB transaction that checks
the version (409 `concurrent_modification`), writes the document and enqueues the event and audit record in the
outbox. Unique keys are enforced by partial unique indexes on `name_key` and the multikey `sku_keys`, cleared on
soft delete so that names and SKUs are released at once.

ARNs (global, site `*`): `atl:sales:*:category/<id>`, `atl:sales:*:product/<id>`, `atl:sales:*:asset/<id>`.

## Authorization

| Action | Permission (checked on) |
|---|---|
| Read categories and products, export | `sales.product.read` (`atl:sales:*:product/*`) |
| Create a category or product | `sales.product.create` |
| Update, bulk activate / deactivate / set category | `sales.product.update` |
| Delete, restore, list deleted entries, bulk delete / restore | `sales.product.delete` |
| Import (create or update by SKU) | `sales.product.create` and `sales.product.update` |
| Read, create, update, delete assets | `sales.asset.<action>` (`atl:sales:*:asset/*`) and `sales.product.read` |

All are global permissions (never granted by project roles). Seeded roles: Bureau and Trésorier get every
`sales.*` permission, Coordinateur and Lab Manager `sales.product.read` and `sales.asset.read`. Seeding only
creates missing roles: on an existing database add the grants to the roles from the administration screens.

**Files**: upload with owner `atl:sales:*:product/<id>`; the files service derives `sales.product.update`
(write) and `sales.product.read` (read). The sales service is not a files delegate.

## HTTP API

OpenAPI: [API reference](/dev/api/sales) (`services/sales/openapi.yaml`). Lists are cursor paginated.

| Method | Path | Notes |
|---|---|---|
| GET, POST | `/v1/sales/categories` | `deleted=true` lists the trash |
| GET, PUT, DELETE | `/v1/sales/categories/{id}` | |
| POST | `/v1/sales/categories/{id}/restore` | |
| GET, POST | `/v1/sales/products?q&category_id&kind&active&deleted` | |
| POST | `/v1/sales/products/bulk` | `activate`, `deactivate`, `delete`, `restore`, `set_category`; outcome per ID |
| GET | `/v1/sales/products/export.csv` | audited (`sales.product.export`) |
| POST | `/v1/sales/products/import?dry_run` | multipart `file`, see [CSV formats](../csv-formats.md#sales-products) |
| GET, PUT, DELETE | `/v1/sales/products/{id}` | |
| POST | `/v1/sales/products/{id}/restore` | |
| GET, POST | `/v1/sales/products/{id}/assets` | |
| PATCH, DELETE | `/v1/sales/products/{id}/assets/{asset}` | |

## Kafka

| Kind | Name | Notes |
|---|---|---|
| out | `sales.category.v1`, `sales.product.v1`, `sales.asset.v1` | `sales.<type>.created`, `updated`, `deleted`, `restored` (the document), `purged` (ID) |
| out | `audit.records.v1` | `sales.<type>.create`, `update`, `delete`, `restore`, `purge`, `sales.product.export`; IDs only |

## Data (MongoDB `sales`)

| Collection | Content |
|---|---|
| `categories` | categories (unique partial index on `name_key`; `deleted_at`, `purge_at`) |
| `products` | products (unique partial multikey index on `sku_keys`; `deleted_at` with `category_id`, `kind`, `active`; `search_terms`; `components.product_id`; `purge_at`) |
| `assets` | product assets (`owner_type`, `owner_id`, `deleted_at`, `_id`; `file_id`) |
| `outbox`, `leases` | pending Kafka messages, lease jobs |

## Jobs

- `sales-purge` (every `SALES_PURGE_INTERVAL`): hard-deletes the products (with their assets) and categories
  deleted more than `SALES_PURGE_DELAY` ago, one transaction per document.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8095` | Listen address |
| `METRICS_ADDR` | `:9195` | Prometheus listener |
| `MONGO_URI`, `MONGO_DATABASE` | `mongodb://localhost:27017/?directConnection=true`, `sales` | MongoDB |
| `KAFKA_BROKERS` | `localhost:19092` | Outbox relay |
| `PRINCIPAL_PUBLIC_KEY` | required | Verifies `X-Atl-Principal` |
| `AUTHZ_URL` | `http://localhost:8081` | authz decisions |
| `SALES_PURGE_DELAY` | `720h` | soft delete → purge delay |
| `SALES_PURGE_INTERVAL` | `1h` | purge job period |

Plus the common `APP_ENV`, `LOG_LEVEL`, `OTEL_EXPORTER_OTLP_ENDPOINT` (see
[environment variables](../quick-start.md#environment-variables)).
