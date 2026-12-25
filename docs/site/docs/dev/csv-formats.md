---
title: CSV formats
description: Columns, value formats, limits and errors of every CSV import and export.
---

# CSV formats

Members, inventory and sales import and export CSV; borrowing only exports. Everything goes through `pkg/csvx` and
`pkg/csvimport`.

## Reading a file

| Rule | Behaviour |
|---|---|
| Request | `multipart/form-data`, field `file`; `dry_run=true` validates without writing |
| Encoding, separator | UTF-8, BOM accepted; `,` or `;`, detected on the first line |
| Header | Required; order and case do not matter; unknown columns are ignored |
| Cells | Trimmed; an empty cell means "not given" |
| Lists | Values separated by `\|` |

A file is checked completely first. If one line is wrong, nothing is written and the answer is 422 with every
error. Otherwise the lines are written one by one, and a failure on one line does not undo the others.

The answer holds `dry_run`, `valid` (number of valid lines), `errors` and, after a real import, `lines` with the
result of each line. At most 1 000 errors are listed; a last one then says that others were left out. An error holds `line` (the header is line 1), `column` and `message`:

| Cause | `column` | `message` |
|---|---|---|
| Missing column | its name | `missing column` |
| Empty required cell | its name | `required` |
| Unreadable value | its name | text such as `invalid number` |
| Refused by the domain | field name, for example `site_ids` | code such as `email`, `max`, `not_found` |
| Broken CSV | empty | parser message |

## Writing a file

UTF-8 with BOM, separator `,`, lists joined with `|`, numbers with a dot. A `'` is added before `=`, `+`, `-` or
`@` at the start of a cell or after a `;`, `,`, tab or line break inside it, so that a spreadsheet never runs it,
whatever separator it uses. Reading a file removes these `'`. Exports follow the filters of the list and the
rights of the caller, and are audited.

| Export | Permission | Notes |
|---|---|---|
| `GET /v1/members/export.csv` | `members.member.export` (step-up) | Contains private fields |
| `GET /v1/inventory/items/export.csv`, `consumables/export.csv` | `inventory.item.read` | Can be imported again to create copies |
| `GET /v1/inventory/locations/export.csv` | `inventory.location.read` | Parents first: can be imported as is |
| `GET /v1/sales/products/export.csv` | `sales.product.read` | Can be imported as is |
| `GET /v1/borrowing/sheets/export.csv` | `borrowing.sheet.read_all` (admin mode) | At most 50 000 lines |

## Members

`POST /v1/members/import`: `members.member.create` on every member, 1 MiB, 500 lines.

| Column | Required | Format |
|---|---|---|
| `first_name`, `last_name` | yes | 1–64 characters |
| `personal_email` | no | Address without display name, up to 254 characters |
| `phone` | no | Optional `+`, then 6–24 digits, spaces or `( ) . -` |
| `poles` | no | List of `tech`, `bike`, `textile`, `mechanics`, `printing_3d`, `communication` |
| `site` | no | One site ID |
| `status` | no | Key of a status; default `active` |

Each line creates the accounts like the [normal creation](./services/members.md#provisioning). Its result holds
`member_id`, or `provisioning_id` and `error` when a step failed and can be retried. Initial passwords are not
returned.

The export has the columns `id`, `first_name`, `last_name`, `display_name`, `workspace_email`, `personal_email`,
`phone`, `poles`, `site`, `status`.

## Inventory

Each import accepts 5 MiB and 5000 lines. A line returns `id`, `short_code` (items), `status` (`created`, or `exists`
for a location) and `error`.

### Items and consumables

`POST /v1/inventory/items/import` takes tools and machines, `POST /v1/inventory/consumables/import` consumables.
Both need `inventory.item.create` on every line.

| Column | Required | Format |
|---|---|---|
| `name` | yes | Up to 200 characters |
| `site` | yes | Site ID |
| `description` | no | Up to 4000 characters |
| `category`, `brand`, `model`, `serial` | no | Up to 64, 100, 100 and 100 characters |
| `location` | no | Location ID, or path of names: `Salle A/Armoire 1` |
| `project_id` | no | Project ID |
| `tags` | no | List, up to 30 |
| `supplier` | no | Up to 200 characters |
| `purchase_price`, `purchase_date` | no | Decimal with `.` or `,`; `YYYY-MM-DD` |
| `custom_fields` | no | `key=value\|key=value`, up to 30 |
| **Items** `kind` | no | `tool` (default) or `machine` |
| **Items** `status` | no | `available` (default), `borrowed`, `in_maintenance`, `out_of_service`, `lost` |
| **Items** `required_training_type_ids` | no | List of up to 20 training IDs |
| **Consumables** `unit` | yes | `piece`, `m`, `g`, `kg`, `ml`, `l`, `sheet` |
| **Consumables** `quantity`, `low_stock_threshold`, `unit_cost` | no | Decimal, 0 or more |

Exports add `id`, `short_code` and `location_id`, which imports ignore.

### Locations

`POST /v1/inventory/locations/import` needs `inventory.location.create` on every site of the file.

| Column | Required | Format |
|---|---|---|
| `site` | yes | Site ID |
| `path` | yes | Names from the root, separated by `/` |
| `type` | yes | Key of a location type of the site (default ones: `room`, `furniture`, `shelf`, `bin`) |
| `description` | no | Up to 1000 characters |

A parent must exist or come earlier in the file. A path that exists is left unchanged. The export adds `id`,
`parent_id` and `short_code`.

## Sales products

`POST /v1/sales/products/import` needs `sales.product.create` and `sales.product.update`: 5 MiB, 5000 lines. A line
creates a product, or updates the one with the same SKU; the SKU of a variant is refused.

| Column | Required | Format |
|---|---|---|
| `sku` | yes | Up to 40 letters, digits, `.`, `_`, `-`; stored in upper case; once per file |
| `name` | yes | Up to 200 characters |
| `price` | yes | Euros, two decimals, `.` or `,`; ignored when a price rule computes it |
| `kind` | no | `good` (default), `service`, `design` |
| `unit` | no | Up to 16 characters |
| `vat_rate` | no | `20` (default), `10`, `5.5`, `2.1`, `0` |
| `cost_price` | no | Euros, excluding VAT |
| `cost_vat_rate` | no | VAT paid on the cost and not recovered: `0` (default), `2.1`, `5.5`, `10`, `20` |
| `category` | no | Name of an existing category, at any level of the tree |
| `active` | no | `true` (default) or `false`; `oui`, `non`, `yes`, `no`, `1`, `0` accepted |
| `description` | no | Up to 5000 characters |
| `supplier_id`, `supplier_ref` | no | Supplier ID in finance, its reference |
| `supplier_url` | no | Page at the retailer, `http` or `https` |
| `inventory_item_id` | no | Inventory item ID |
| `attributes` | no | `key=value\|key=value`, checked against the category and those above it |

On an update, an empty cell keeps the current value; variants, bundles, task templates, option groups, personalisation
fields, price rule and position do not change. The export adds `id`.
