# Sales

A generic catalogue and order layer (`services/sales`) through which the makerspace sells everything it makes:
embroidered clothing, 3D prints and more. It does not replace quotes, invoices or projects: it generates them and
keeps them linked. Reference: [sales](../site/docs/dev/services/sales.md) and
[projects](../site/docs/dev/services/projects.md). Decisions:
[sales tree](./decisions/2026-12-23-sales-tree.md), [prices and variants](./decisions/2026-12-24-dynamic-pricing.md).

```
catalogue → order → quote → invoices          (finance)
                 ↘ project → production items (projects)
                 ↘ purchases                  (finance)
```

## Principles

- **The order is the hub of the sale.** Quote and invoice lines come from its lines and can be edited until issuing.
  After that, only credit notes correct them.
- **The project is the source of truth of completion.** The order only shows a read-only summary of it.
- **Generic.** Nothing is specific to clothing: categories declare attributes, personalisation and options.
- **Optional.** Plain lines, variants and bundles work without categories, options or personalisation.
- **One item per unit sold, and one per option of each unit.** Units can be grouped under one code, so that a box of
  20 hoodies needs one label.
- **History is kept.** A failed piece stays in the project and gets a replacement; an amended order keeps its versions.
- Quotes and invoices made without an order keep working.

| Service | Owns |
|---|---|
| `sales` | Catalogue, promotions, orders, links to assets and purchases |
| `finance` | Quotes, invoices, payments, purchases |
| `projects` | Project, modules and presets, roles, needs, costs, production items, tasks, designs, labels |
| `files`, `inventory` | Files; stock |

## Who uses it

| Person | Needs |
|---|---|
| Treasurer | Take the order with its options and personalisation; apply promotions; produce the quote, invoices and project |
| Staff | See each piece with its options, text and files, scan it, update it, know what remains or is waited for, report a failure |
| Designer | Add designs in bulk: common to the order, to a line, or for one piece; change it later |
| Manager | Follow progress, delays, failures and margin over several orders, and the workload in each project |
| Client | No account. Receives a readable quote and invoice by e-mail |

## Rules

- **Catalogue tree**: a category passes its attributes, personalisation fields and option groups to everything below
  it, and each level can replace what it inherits. Its default settings only prefill new products, except its price rule,
  which the products can follow.
- **Variants**: a category says which attributes are chosen when selling (size, colour…) and their usual values; each
  product changes them freely. Only the combinations created on the product exist, and the sale only offers these.
- **Prices**: typed, or the cost plus an amount or a percentage, for a category, a product or one variant. A supplier cost
  can differ for each variant. VAT that the association cannot recover is part of the cost.
- **Options**: a product accepts whole categories as option groups. An option is a product of these categories, with
  its own price, and can have options itself.
- **Personalisation**: texts, files or images asked by a category or a product and filled on each line. What is
  required is checked when the order is confirmed, then on the lines an amendment adds or changes, not on a draft.
- **Sourcing** of a line: `resold` (we supply it), `customer_supplied` (free, its receipt is tracked) or
  `service_only` (only the work is sold).
- **Promotions**: percentage or amount, on a line, product, category or order. The discount is a line of the invoice.
  Managing them needs a dedicated permission, and each use is audited.
- **Invoices**: full, deposit or per delivery. Nothing can be billed twice.
- **PDF**: quotes and invoices always store the whole tree. The user chooses how the PDF shows it: options as a tree or
  summed up, personalisation and pictures shown or not. A picture used by many lines is printed once.
- **Stock**: confirming an order reserves its resold items, so that a unit is never promised twice. A shortage opens a
  purchase need.
- **Production**: each unit and each option has its own status, `waiting` included. A unit is complete when it and all
  its options are. After an amendment, the update is started from the project; work already started is never thrown
  away, even when the order no longer asks for it.
- **Ready**: the order becomes ready by itself when everything is made, no failure waits for a replacement and no task of
  the order or of a group is left.
- **Tasks** come from the product, per unit or once per order.
- **Trace**: supplier purchase → item → order line → customer invoice, with the margin of the order.
- **Rights**: project roles can receive item permissions, never treasury or global ones.

## Limits

- Projects created before the sales module keep their `products`; they are not migrated.
- Materials used from the stock are not counted in the margin.
