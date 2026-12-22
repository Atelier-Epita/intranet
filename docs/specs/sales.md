# Sales

A generic catalogue and order layer (`services/sales`) through which the makerspace sells everything it makes:
embroidered clothing, 3D prints and more. It does not replace quotes, invoices or projects: it generates them and
keeps them linked. Reference: [service page](../site/docs/dev/services/sales.md).

```
catalogue → order → quote → invoices          (finance)
                 ↘ project → production items (projects)
                 ↘ purchases                  (finance)
```

## Principles

- **The order is the hub.** Quote and invoice lines come from its lines and can be edited until issuing. After that,
  only credit notes correct them.
- **Generic.** Nothing is specific to clothing: each category declares its own attributes.
- **One item per unit sold.** Items can be grouped under one code, so that a box of 20 hoodies needs one label.
- **History is kept.** A failed piece stays in the order and gets a replacement; an amended order keeps its versions.
- Quotes and invoices made without an order keep working.

| Service | Owns |
|---|---|
| `sales` | Catalogue, promotions, orders, production items and tasks, links to assets |
| `finance` | Quotes, invoices, payments, purchases |
| `projects` | Project, roles, needs, costs |
| `files`, `inventory` | Files; stock |

## Who uses it

| Person | Needs |
|---|---|
| Treasurer | Take the order, with pieces from the client or resold from a supplier; apply promotions; produce the quote, invoices and project |
| Staff | See each piece with its text and files, scan it, update its tasks, know what remains, report a failure |
| Designer | Add designs in bulk: common to the order, to a line, or for one piece; change it later |
| Manager | Follow progress, delays, failures, workload and margin over several orders |
| Client | No account. Receives a readable quote and invoice by e-mail |

## Rules

- **Sourcing** of a line: `resold` (we supply it), `customer_supplied` (free, its receipt is tracked) or
  `service_only` (only the work is sold).
- **Promotions**: percentage or amount, on a line, product, category or order. The discount is a line of the invoice.
  Managing them needs a dedicated permission, and each use is audited.
- **Invoices**: full, deposit or per delivery. Nothing can be billed twice.
- **Stock**: confirming an order reserves its resold items, so that a unit is never promised twice. A shortage opens a
  purchase need.
- **Tasks** come from the product, per unit or once per order.
- **Trace**: supplier purchase → item → order line → customer invoice, with the margin of the order.
- **Rights**: project roles can receive item permissions, never treasury or global ones.

## Limits

- Projects created before the sales module keep their `products`; they are not migrated.
- Materials used from the stock are not counted in the margin.
