import type { Item, ItemInput, ItemPatch, Kind, Unit } from '../../api/inventoryTypes';
import { splitList } from './queries';

/** Editable values of the item form (strings as typed). */
export interface ItemValues {
  kind: Kind;
  name: string;
  description: string;
  category: string;
  brand: string;
  model: string;
  serial: string;
  site_id: string;
  location_id: string;
  project_id: string;
  tags: string;
  required_training_type_ids: string[];
  supplier: string;
  price: string;
  purchase_date: string;
  custom_fields: string;
  unit: Unit;
  quantity: string;
  low_stock_threshold: string;
  unit_cost: string;
}

export const EMPTY_ITEM: ItemValues = {
  kind: 'tool',
  name: '',
  description: '',
  category: '',
  brand: '',
  model: '',
  serial: '',
  site_id: '',
  location_id: '',
  project_id: '',
  tags: '',
  required_training_type_ids: [],
  supplier: '',
  price: '',
  purchase_date: '',
  custom_fields: '',
  unit: 'piece',
  quantity: '',
  low_stock_threshold: '',
  unit_cost: '',
};

const num = (v: number | undefined) => (v === undefined ? '' : String(v));

export function valuesOf(item: Item): ItemValues {
  return {
    kind: item.kind,
    name: item.name,
    description: item.description ?? '',
    category: item.category ?? '',
    brand: item.brand ?? '',
    model: item.model ?? '',
    serial: item.serial ?? '',
    site_id: item.site_id,
    location_id: item.location_id ?? '',
    project_id: item.project_id ?? '',
    tags: (item.tags ?? []).join(', '),
    required_training_type_ids: item.required_training_type_ids ?? [],
    supplier: item.purchase?.supplier ?? '',
    price: num(item.purchase?.price),
    purchase_date: item.purchase?.date ?? '',
    custom_fields: Object.entries(item.custom_fields ?? {})
      .map(([k, v]) => `${k}=${v}`)
      .join('\n'),
    unit: item.unit ?? 'piece',
    quantity: num(item.quantity),
    low_stock_threshold: num(item.low_stock_threshold),
    unit_cost: num(item.unit_cost),
  };
}

/** Parses a decimal typed with a dot or a comma; undefined when empty, NaN when invalid. */
export function decimal(value: string): number | undefined {
  const s = value.trim().replace(',', '.');
  return s === '' ? undefined : Number(s);
}

/** Parses `key=value` lines into custom fields. */
export function parseCustomFields(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const line of text.split('\n')) {
    const i = line.indexOf('=');
    if (i > 0) out[line.slice(0, i).trim()] = line.slice(i + 1).trim();
  }
  return out;
}

/** Client-side validation mirroring the inventory schema limits. */
export function validateItem(v: ItemValues, create: boolean): Record<string, string> {
  const errors: Record<string, string | undefined> = {};
  if (!v.name.trim()) errors.name = 'required';
  else if (v.name.length > 200) errors.name = 'max';
  if (create && !v.site_id) errors.site_id = 'required';
  for (const key of ['price', 'quantity', 'low_stock_threshold', 'unit_cost'] as const) {
    const n = decimal(v[key]);
    if (n !== undefined && (Number.isNaN(n) || n < 0)) errors[key] = 'invalid';
  }
  if (splitList(v.tags).some((tag) => tag.length > 40)) errors.tags = 'max';
  if (v.custom_fields.split('\n').some((l) => l.trim() && l.indexOf('=') <= 0)) {
    errors.custom_fields = 'invalid';
  }
  return Object.fromEntries(Object.entries(errors).filter(([, e]) => e)) as Record<string, string>;
}

const blank = (s: string) => (s.trim() === '' ? undefined : s.trim());

function common(v: ItemValues) {
  const price = decimal(v.price);
  const purchase =
    price !== undefined || v.purchase_date || v.supplier.trim()
      ? { price, date: v.purchase_date || undefined, supplier: blank(v.supplier) }
      : undefined;
  return {
    name: v.name.trim(),
    description: blank(v.description),
    category: blank(v.category),
    brand: blank(v.brand),
    model: blank(v.model),
    serial: blank(v.serial),
    tags: splitList(v.tags),
    required_training_type_ids: v.kind === 'consumable' ? undefined : v.required_training_type_ids,
    purchase,
    custom_fields: parseCustomFields(v.custom_fields),
    unit_cost: v.kind === 'consumable' ? decimal(v.unit_cost) : undefined,
  };
}

export function toInput(v: ItemValues): ItemInput {
  const consumable = v.kind === 'consumable';
  return {
    ...common(v),
    kind: v.kind,
    site_id: v.site_id,
    location_id: v.location_id || undefined,
    project_id: blank(v.project_id),
    unit: consumable ? v.unit : undefined,
    quantity: consumable ? decimal(v.quantity) : undefined,
    low_stock_threshold: consumable ? decimal(v.low_stock_threshold) : undefined,
  };
}

/** Patch of an existing item (site, location and status have dedicated actions). */
export function toPatch(v: ItemValues, version: number): ItemPatch {
  const threshold = decimal(v.low_stock_threshold);
  const consumable = v.kind === 'consumable';
  return {
    ...common(v),
    description: v.description.trim(),
    category: v.category.trim(),
    brand: v.brand.trim(),
    model: v.model.trim(),
    serial: v.serial.trim(),
    project_id: v.project_id.trim(),
    low_stock_threshold: consumable ? threshold : undefined,
    clear_low_stock_threshold: consumable && threshold === undefined ? true : undefined,
    version,
  };
}
