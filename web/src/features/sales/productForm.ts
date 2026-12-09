import type { Attribute, Product, ProductInput, ProductKind, TaskMode } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { centsToInput, parseMoney } from '../../lib/money';

export const SKU_RE = /^[A-Z0-9][A-Z0-9._-]{0,39}$/;
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const NUMBER_RE = /^-?\d+(\.\d+)?$/;
const ULID_RE = /^[0-9A-HJKMNP-TV-Z]{26}$/;

export const MAX_COMPONENT_QTY = 1000;

export interface VariantValues {
  sku: string;
  values: Record<string, string>;
  delta: string;
  inventory_item_id: string;
  active: boolean;
}

export interface ComponentValues {
  product_id: string;
  /** Display name of the picked product. */
  label: string;
  variant_sku: string;
  quantity: string;
}

export interface TaskValues {
  name: string;
  mode: TaskMode;
  description: string;
}

/** Editable state of the product form (amounts as typed strings). */
export interface ProductValues {
  sku: string;
  name: string;
  description: string;
  kind: ProductKind;
  unit: string;
  price: string;
  vat: string;
  cost: string;
  active: boolean;
  category_id: string;
  supplier_id: string;
  supplier_ref: string;
  inventory_item_id: string;
  attributes: Record<string, string>;
  variant_axes: string[];
  variants: VariantValues[];
  components: ComponentValues[];
  tasks: TaskValues[];
}

/** Signed euro string of cents ("-2,50"). */
export function deltaToInput(cents: number, lang = 'fr'): string {
  if (!cents) return '';
  return (cents < 0 ? '-' : '') + centsToInput(Math.abs(cents), lang);
}

/** Parses a signed euro amount; '' is zero, undefined when invalid. */
export function parseDelta(value: string): number | undefined {
  const s = value.trim();
  if (!s) return 0;
  const negative = s.startsWith('-');
  const cents = parseMoney(negative ? s.slice(1) : s.replace(/^\+/, ''));
  if (cents === undefined) return undefined;
  return negative ? -cents : cents;
}

/** Form state of a product (empty form without one). */
export function productValues(p?: Product, lang = 'fr'): ProductValues {
  return {
    sku: p?.sku ?? '',
    name: p?.name ?? '',
    description: p?.description ?? '',
    kind: p?.kind ?? 'good',
    unit: p?.unit ?? '',
    price: p ? centsToInput(p.price_cents, lang) : '',
    vat: String(p?.vat_rate_bp ?? 2000),
    cost: p?.cost_cents === undefined ? '' : centsToInput(p.cost_cents, lang),
    active: p?.active ?? true,
    category_id: p?.category_id ?? '',
    supplier_id: p?.supplier_id ?? '',
    supplier_ref: p?.supplier_ref ?? '',
    inventory_item_id: p?.inventory_item_id ?? '',
    attributes: { ...(p?.attributes ?? {}) },
    variant_axes: [...(p?.variant_axes ?? [])],
    variants: (p?.variants ?? []).map((v) => ({
      sku: v.sku,
      values: { ...v.values },
      delta: deltaToInput(v.price_delta_cents, lang),
      inventory_item_id: v.inventory_item_id ?? '',
      active: v.active,
    })),
    components: (p?.components ?? []).map((c) => ({
      product_id: c.product_id,
      label: c.product_id,
      variant_sku: c.variant_sku ?? '',
      quantity: String(c.quantity),
    })),
    tasks: (p?.tasks ?? []).map((t) => ({
      name: t.name,
      mode: t.mode,
      description: t.description ?? '',
    })),
  };
}

/** Checks one attribute value as typed; returns a validation code or undefined. */
export function checkAttribute(a: Attribute, value: string): string | undefined {
  const v = value.trim();
  if (!v) return undefined;
  switch (a.type) {
    case 'number':
      return NUMBER_RE.test(v.replace(',', '.')) ? undefined : 'attr_number';
    case 'date':
      return DATE_RE.test(v) && !Number.isNaN(Date.parse(v)) ? undefined : 'attr_date';
    case 'bool':
      return v === 'true' || v === 'false' ? undefined : 'attr_bool';
    case 'enum':
      return a.options?.includes(v) ? undefined : 'oneof';
    default:
      return v.length > 200 ? 'max' : undefined;
  }
}

/** Normalised attribute value sent to the API (decimal point for numbers). */
function attributeValue(a: Attribute | undefined, value: string): string {
  const v = value.trim();
  return a?.type === 'number' ? v.replace(',', '.') : v;
}

function cleanAttributes(
  values: Record<string, string>,
  schema: readonly Attribute[],
  keep: (key: string) => boolean,
): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [k, raw] of Object.entries(values)) {
    const a = schema.find((s) => s.key === k);
    const v = attributeValue(a, raw);
    if (v && a && keep(k)) out[k] = v;
  }
  return out;
}

/**
 * Converts the form state to an API input with client-side validation; `input` is undefined
 * when a field is invalid. Server checks (category schema, bundles, duplicates) still apply.
 */
export function productInput(
  v: ProductValues,
  schema: readonly Attribute[],
): { input?: ProductInput; errors: FieldErrors } {
  const errors: FieldErrors = {};
  const sku = v.sku.trim().toUpperCase();
  if (sku && !SKU_RE.test(sku)) errors.sku = 'sku_format';
  if (!v.name.trim()) errors.name = 'required';
  const price = parseMoney(v.price);
  if (price === undefined) errors.price_cents = v.price.trim() ? 'amount' : 'required';
  const cost = v.cost.trim() ? parseMoney(v.cost) : null;
  if (cost === undefined) errors.cost_cents = 'amount';
  if (v.supplier_ref.trim() && !v.supplier_id) errors.supplier_ref = 'requires_supplier';
  for (const id of ['supplier_id', 'inventory_item_id'] as const) {
    if (v[id] && !ULID_RE.test(v[id])) errors[id] = 'format';
  }

  const axes = v.variant_axes.filter((a) => schema.some((s) => s.key === a));
  for (const a of schema) {
    if (axes.includes(a.key)) continue;
    const code = checkAttribute(a, v.attributes[a.key] ?? '');
    if (code) errors[`attributes.${a.key}`] = code;
  }

  const skus = new Set(sku ? [sku] : []);
  const variants = v.variants.map((x, i) => {
    const at = `variants[${i}].`;
    const vsku = x.sku.trim().toUpperCase();
    if (!SKU_RE.test(vsku)) errors[`${at}sku`] = vsku ? 'sku_format' : 'required';
    else if (skus.has(vsku)) errors[`${at}sku`] = 'duplicate';
    skus.add(vsku);
    const delta = parseDelta(x.delta);
    if (delta === undefined) errors[`${at}price_delta_cents`] = 'amount';
    for (const key of axes) {
      const a = schema.find((s) => s.key === key) as Attribute;
      const value = (x.values[key] ?? '').trim();
      const code = value ? checkAttribute(a, value) : 'required';
      if (code) errors[`${at}values.${key}`] = code;
    }
    return {
      sku: vsku,
      values: cleanAttributes(x.values, schema, (k) => axes.includes(k)),
      price_delta_cents: delta ?? 0,
      ...(x.inventory_item_id ? { inventory_item_id: x.inventory_item_id } : {}),
      active: x.active,
    };
  });
  if (variants.length > 0 && axes.length === 0) errors.variants = 'requires_axes';
  if (variants.length > 0 && v.components.length > 0) errors.components = 'bundle_with_variants';

  const components = v.components.map((c, i) => {
    const q = Number(c.quantity);
    if (!c.product_id) errors[`components[${i}].product_id`] = 'required';
    if (!Number.isInteger(q) || q < 1 || q > MAX_COMPONENT_QTY) {
      errors[`components[${i}].quantity`] = 'quantity_range';
    }
    return {
      product_id: c.product_id,
      ...(c.variant_sku.trim() ? { variant_sku: c.variant_sku.trim().toUpperCase() } : {}),
      quantity: q,
    };
  });

  const names = new Set<string>();
  const tasks = v.tasks.map((t, i) => {
    const name = t.name.trim();
    if (!name) errors[`tasks[${i}].name`] = 'required';
    else if (names.has(name.toLowerCase())) errors[`tasks[${i}].name`] = 'duplicate';
    names.add(name.toLowerCase());
    return {
      name,
      mode: t.mode,
      ...(t.description.trim() ? { description: t.description.trim() } : {}),
    };
  });

  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      sku,
      name: v.name.trim(),
      description: v.description.trim(),
      kind: v.kind,
      unit: v.unit.trim(),
      price_cents: price as number,
      vat_rate_bp: Number(v.vat),
      cost_cents: cost ?? null,
      active: v.active,
      category_id: v.category_id,
      supplier_id: v.supplier_id,
      supplier_ref: v.supplier_ref.trim(),
      inventory_item_id: v.inventory_item_id,
      attributes: cleanAttributes(v.attributes, schema, (k) => !axes.includes(k)),
      variant_axes: axes,
      variants,
      components,
      tasks,
    },
  };
}

/** Maps server codes that are ambiguous out of context to sales-specific messages. */
export function salesFieldErrors(errors: FieldErrors): FieldErrors {
  const out: FieldErrors = {};
  for (const [k, code] of Object.entries(errors)) {
    if (code === 'format' && (k === 'sku' || /^variants\[\d+\]\.sku$/.test(k))) {
      out[k] = 'sku_format';
    } else if (code === 'range' && /^components\[\d+\]\.quantity$/.test(k)) {
      out[k] = 'quantity_range';
    } else if (code === 'range' && /(price_cents|cost_cents|price_delta_cents)$/.test(k)) {
      out[k] = 'amount';
    } else if (['number', 'date', 'bool'].includes(code) && /(^attributes\.|\.values\.)/.test(k)) {
      out[k] = `attr_${code}`;
    } else {
      out[k] = code;
    }
  }
  return out;
}
