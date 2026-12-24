import type {
  Attribute,
  CategoryDefaults,
  Product,
  ProductInput,
  ProductKind,
} from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { centsToInput, parseMoney } from '../../lib/money';
import { checkAttribute, cleanAttributes, SKU_RE } from './attributeValues';
import {
  type FieldValues,
  fieldsInput,
  fieldValues,
  type GroupValues,
  groupsInput,
  groupValues,
  optionErrorCode,
  type TaskValues,
  tasksInput,
  taskValues,
} from './optionForm';
import { isComputed, type RuleValues, ruleInput, ruleValues } from './pricing';
import { recode } from './recode';
import {
  axesOf,
  canBeAxis,
  MAX_AXES,
  optionsInput,
  type VariantValues,
  variantsInput,
  variantValues,
} from './variantForm';

const ULID_RE = /^[0-9A-HJKMNP-TV-Z]{26}$/;

const MAX_COMPONENT_QTY = 1000;

export interface ComponentValues {
  product_id: string;
  variant_sku: string;
  quantity: string;
}

/** Editable state of the product form (amounts as typed strings). */
export interface ProductValues {
  sku: string;
  name: string;
  description: string;
  kind: ProductKind;
  unit: string;
  /** Typed price, used when the rule is fixed. */
  price: string;
  rule: RuleValues;
  vat: string;
  cost: string;
  /** VAT paid on the cost and not recovered ('0' when it is). */
  cost_vat: string;
  active: boolean;
  category_id: string;
  supplier_id: string;
  supplier_ref: string;
  supplier_url: string;
  inventory_item_id: string;
  attributes: Record<string, string>;
  variant_axes: string[];
  /** Values offered on an axis, once they differ from those of the category. */
  options: Record<string, string[]>;
  variants: VariantValues[];
  components: ComponentValues[];
  tasks: TaskValues[];
  option_groups: GroupValues[];
  fields: FieldValues[];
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
    // A fixed price is the one of `price`.
    rule: isComputed(p?.pricing?.mode)
      ? ruleValues(p?.pricing, 'fixed', lang)
      : { mode: p?.pricing?.mode || 'fixed', value: '' },
    vat: String(p?.vat_rate_bp ?? 2000),
    cost: centsToInput(p?.cost_cents, lang),
    cost_vat: String(p?.cost_vat_rate_bp ?? 0),
    active: p?.active ?? true,
    category_id: p?.category_id ?? '',
    supplier_id: p?.supplier_id ?? '',
    supplier_ref: p?.supplier_ref ?? '',
    supplier_url: p?.supplier_url ?? '',
    inventory_item_id: p?.inventory_item_id ?? '',
    attributes: p?.attributes ?? {},
    variant_axes: p?.variant_axes ?? [],
    options: p?.attribute_options ?? {},
    variants: variantValues(p?.variants ?? [], lang),
    components: (p?.components ?? []).map((c) => ({
      product_id: c.product_id,
      variant_sku: c.variant_sku ?? '',
      quantity: String(c.quantity),
    })),
    tasks: taskValues(p?.tasks),
    option_groups: groupValues(p?.option_groups),
    fields: fieldValues(p?.fields),
  };
}

/** Values a category gives to its new products. */
type Prefilled = Pick<
  ProductValues,
  'kind' | 'unit' | 'vat' | 'tasks' | 'rule' | 'cost_vat' | 'variant_axes'
>;

const PREFILLED = ['kind', 'unit', 'vat', 'tasks', 'rule', 'cost_vat', 'variant_axes'] as const;

/** Starting values of a product created in a category with these settings. */
export function defaultValues(
  defaults: CategoryDefaults = {},
  schema: readonly Attribute[] = [],
): Prefilled {
  const { kind, unit, vat, tasks, rule, cost_vat } = productValues();
  return {
    kind: defaults.kind || kind,
    unit: defaults.unit || unit,
    vat: typeof defaults.vat_rate_bp === 'number' ? String(defaults.vat_rate_bp) : vat,
    tasks: defaults.tasks ? taskValues(defaults.tasks) : tasks,
    rule: isComputed(defaults.pricing?.mode) ? { mode: 'inherit', value: '' } : rule,
    cost_vat:
      typeof defaults.cost_vat_rate_bp === 'number' ? String(defaults.cost_vat_rate_bp) : cost_vat,
    variant_axes: schema
      .filter((a) => a.variant && canBeAxis(a))
      .slice(0, MAX_AXES)
      .map((a) => a.key),
  };
}

/** Changes replacing the prefill `from` by `to`, except where the user typed something else. */
export function reprefill(v: ProductValues, from: Prefilled, to: Prefilled): Partial<Prefilled> {
  const kept = PREFILLED.filter(
    (key) =>
      JSON.stringify(v[key]) === JSON.stringify(from[key]) &&
      !(key === 'variant_axes' && v.variants.length > 0),
  );
  return Object.fromEntries(kept.map((key) => [key, to[key]]));
}

/** Address safe to open in a tab, undefined for anything but http(s). */
export function webUrl(value: string): string | undefined {
  const url = URL.parse(value.trim());
  return url && /^https?:$/.test(url.protocol) ? url.href : undefined;
}

/**
 * Converts the form state to an API input with client-side validation; `input` is undefined
 * when a field is invalid; `schema` holds the inherited attributes too. Server checks (category schema, bundles, duplicates) still apply.
 */
export function productInput(
  v: ProductValues,
  schema: readonly Attribute[],
  inheritedFields: Iterable<string> = [],
): { input?: ProductInput; errors: FieldErrors } {
  const errors: FieldErrors = {};
  const sku = v.sku.trim().toUpperCase();
  if (sku && !SKU_RE.test(sku)) errors.sku = 'sku_format';
  if (!v.name.trim()) errors.name = 'required';
  const price = parseMoney(v.price);
  if (v.rule.mode === 'fixed' && price === undefined)
    errors.price_cents = v.price.trim() ? 'amount' : 'required';
  const cost = v.cost.trim() ? parseMoney(v.cost) : null;
  if (cost === undefined) errors.cost_cents = 'amount';
  const pricing = ruleInput(v.rule, 'pricing.', errors, { typed: false });
  if (v.supplier_url.trim() && !webUrl(v.supplier_url)) errors.supplier_url = 'web_url';
  if (v.supplier_ref.trim() && !v.supplier_id) errors.supplier_ref = 'requires_supplier';
  for (const id of ['supplier_id', 'inventory_item_id'] as const) {
    if (v[id] && !ULID_RE.test(v[id])) errors[id] = 'format';
  }

  const axes = axesOf(v, schema).map((a) => a.key);
  for (const a of schema) {
    if (axes.includes(a.key)) continue;
    const code = checkAttribute(a, v.attributes[a.key] ?? '');
    if (code) errors[`attributes.${a.key}`] = code;
  }

  const variants = variantsInput(v, schema, errors);
  if (pricing.mode !== 'fixed' && cost === null && variants.length === 0) {
    errors.cost_cents = 'cost_required';
  }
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

  const tasks = tasksInput(v.tasks, errors);
  const option_groups = groupsInput(v.option_groups, errors);
  const fields = fieldsInput(v.fields, errors, inheritedFields);

  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      sku,
      name: v.name.trim(),
      description: v.description.trim(),
      kind: v.kind,
      unit: v.unit.trim(),
      // Computed by the server unless the rule is fixed.
      price_cents: price ?? 0,
      pricing,
      vat_rate_bp: Number(v.vat),
      cost_cents: cost ?? null,
      cost_vat_rate_bp: Number(v.cost_vat),
      active: v.active,
      category_id: v.category_id,
      supplier_id: v.supplier_id,
      supplier_ref: v.supplier_ref.trim(),
      supplier_url: v.supplier_url.trim(),
      inventory_item_id: v.inventory_item_id,
      attributes: cleanAttributes(v.attributes, schema, (k) => !axes.includes(k)),
      attribute_options: optionsInput(v, schema),
      variant_axes: axes,
      variants,
      components,
      tasks,
      option_groups,
      fields,
    },
  };
}

/** Maps server codes that are ambiguous out of context to sales-specific messages. */
export const salesFieldErrors = (errors: FieldErrors) =>
  recode(errors, (key, code) => {
    if (code === 'format' && /^(variants\[\d+\]\.)?sku$/.test(key)) return 'sku_format';
    if (code === 'range' && /^components\[\d+\]\.quantity$/.test(key)) return 'quantity_range';
    if (code === 'range' && /(price_cents|cost_cents)$/.test(key)) return 'amount';
    if (code === 'range' && /pricing\.value$/.test(key)) return 'markup';
    if (code === 'url' && key === 'supplier_url') return 'web_url';
    if (['number', 'date', 'bool'].includes(code) && /(^attributes\.|\.values\.)/.test(key)) {
      return `attr_${code}`;
    }
    return optionErrorCode(key, code) ?? code;
  });
