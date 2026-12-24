import type { ProductionItem, ProductionTask } from '../api/projectProductionTypes';
import type {
  Asset,
  Category,
  EffectiveCategory,
  Order,
  OrderLine,
  Product,
  ProductConfiguration,
  Promotion,
  Variant,
} from '../api/salesTypes';
import { Permissions } from '../lib/permissions';

/** Every sales permission, and the production ones of the projects (seller). */
export const SELLER = Object.values(Permissions).filter((p) => /^(sales|projects\.item)\./.test(p));

export function category(o: Partial<Category> = {}): Category {
  return {
    id: 'C1',
    version: 1,
    position: 0,
    name: 'Textile',
    description: '',
    parent_id: '',
    attributes: [
      { key: 'size', label: 'Taille', type: 'enum', required: true, options: ['S', 'M'] },
      { key: 'material', label: 'Matière', type: 'text', required: false },
    ],
    option_groups: [],
    fields: [],
    defaults: {},
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

/** Settings of `category()`, which inherits nothing. */
export function effective(o: Partial<EffectiveCategory> = {}): EffectiveCategory {
  return { attributes: category().attributes, option_groups: [], fields: [], defaults: {}, ...o };
}

/** Size S of `product()`, at the price of the article. */
export function variant(o: Partial<Variant> = {}): Variant {
  return {
    sku: 'TS-01-S',
    values: { size: 'S' },
    pricing: { mode: 'inherit', value: 0 },
    price_cents: 1250,
    active: true,
    ...o,
  };
}

export function product(o: Partial<Product> = {}): Product {
  return {
    id: 'P1',
    version: 1,
    position: 0,
    sku: 'TS-01',
    name: 'T-shirt brodé',
    description: '',
    kind: 'good',
    unit: 'pièce',
    price_cents: 1250,
    pricing: { mode: 'fixed', value: 0 },
    cost_vat_rate_bp: 0,
    vat_rate_bp: 2000,
    active: true,
    category_id: 'C1',
    supplier_id: '',
    supplier_ref: '',
    inventory_item_id: '',
    attributes: { material: 'Coton' },
    variant_axes: ['size'],
    variants: [variant()],
    components: [],
    tasks: [],
    option_groups: [],
    fields: [],
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function asset(o: Partial<Asset> = {}): Asset {
  return {
    id: 'A1',
    version: 1,
    owner_type: 'product',
    owner_id: 'P1',
    file_id: 'F1',
    name: 'logo.dst',
    role: 'design',
    scope: 'order',
    notes: '',
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function promotion(o: Partial<Promotion> = {}): Promotion {
  return {
    id: 'PR1',
    version: 1,
    name: 'Rentrée',
    description: '',
    code: 'RENTREE',
    kind: 'percent',
    value: 1000,
    scope: 'order',
    product_ids: [],
    category_ids: [],
    starts_on: '',
    ends_on: '',
    min_order_cents: 0,
    stacking: 'cumulative',
    active: true,
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function orderLine(o: Partial<OrderLine> = {}): OrderLine {
  return {
    id: 'L1',
    product_id: 'P1',
    sku: 'TS-01-S',
    variant_sku: 'TS-01-S',
    description: 'T-shirt brodé',
    quantity: 2,
    unit: 'pièce',
    unit_price_cents: 1250,
    vat_rate_bp: 2000,
    discount_bp: 0,
    sourcing: 'resold',
    attributes: { size: 'S' },
    file_ids: [],
    received_quantity: 0,
    net_cents: 2500,
    discount_cents: 0,
    invoiced_quantity: 0,
    invoiced_discount_cents: 0,
    ...o,
  };
}

/** An article accepting the options of `GROUP`, with a required picture. */
export const CONFIGURATION: ProductConfiguration = {
  fields: [{ key: 'design', label: 'Visuel', type: 'image', required: true }],
  option_groups: [{ category_id: 'C2', name: 'Finitions', required: true, max: 2 }],
};

/** Subcategory of the option group. */
export const OPTION_CATEGORIES = [
  category(),
  category({ id: 'C2', name: 'Finitions', attributes: [] }),
  category({ id: 'C3', name: 'Marquage', parent_id: 'C2', attributes: [] }),
];

/** An option of the group, with a text to fill in. */
export const optionProduct = (o: Partial<Product> = {}) =>
  product({
    id: 'P2',
    sku: 'MARQ',
    name: 'Marquage texte',
    kind: 'service',
    category_id: 'C3',
    price_cents: 300,
    variants: [],
    variant_axes: [],
    attributes: {},
    ...o,
  });

const ALLOWED = {
  edit: true,
  delete: true,
  confirm: true,
  cancel: true,
  advance: false,
  quote: true,
  invoice: false,
  receive: true,
  project: true,
};

export function order(o: Partial<Order> = {}): Order {
  return {
    id: 'O1',
    version: 1,
    site_id: 'paris',
    number: 'C-PARIS-2026-0001',
    status: 'draft',
    customer_id: 'CU1',
    subject: 'Club de judo',
    notes: '',
    lines: [orderLine()],
    promotions: [],
    totals: {
      goods_cents: 2500,
      discount_cents: 0,
      net_cents: 2500,
      vat_cents: 500,
      gross_cents: 3000,
      breakdown: [{ rate_bp: 2000, base_cents: 2500, vat_cents: 500 }],
    },
    revision: 0,
    documents: [],
    capabilities: ALLOWED,
    next_status: 'confirmed',
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function productionTask(o: Partial<ProductionTask> = {}): ProductionTask {
  return {
    id: 'T1',
    version: 1,
    order_id: 'O1',
    site_id: 'paris',
    project_id: 'PR1',
    item_id: 'I1',
    name: 'Embroider',
    mode: 'per_unit',
    position: 1,
    status: 'todo',
    asset_ids: [],
    ...o,
  };
}

export function productionItem(o: Partial<ProductionItem> = {}): ProductionItem {
  return {
    id: 'I1',
    version: 1,
    order_id: 'O1',
    site_id: 'paris',
    project_id: 'PR1',
    kind: 'unit',
    name: 'Hoodie',
    code: 'P-7K3QZ0MD',
    index: 2,
    count: 20,
    attributes: { size: 'M' },
    status: 'todo',
    tasks: [productionTask()],
    capabilities: { update: true, update_task: true, report_failure: true, print: true },
    created_at: '2026-12-01T10:00:00Z',
    updated_at: '2026-12-01T10:00:00Z',
    ...o,
  };
}
