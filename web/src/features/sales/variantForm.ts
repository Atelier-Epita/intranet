import type { Attribute, Product, VariantInput } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { centsToInput, parseMoney } from '../../lib/money';
import { checkAttribute, SKU_RE } from './attributeValues';
import { type RuleValues, ruleInput, ruleValues } from './pricing';

export const MAX_VARIANTS = 400;
export const MAX_AXES = 3;
export const MAX_AXIS_VALUES = 100;
const MAX_SKU = 40;

export interface VariantValues {
  sku: string;
  /** Value by axis: the combination sold. */
  values: Record<string, string>;
  /** Supplier price excluding VAT; '' for the one of the article. */
  cost: string;
  rule: RuleValues;
  inventory_item_id: string;
  active: boolean;
}

/** What the variants of the product form depend on. */
export interface VariantState {
  sku: string;
  name: string;
  variant_axes: string[];
  /** Values offered on an axis, once they differ from those of the category. */
  options: Record<string, string[]>;
  variants: VariantValues[];
}

export const variantValues = (variants: Product['variants'], lang = 'fr'): VariantValues[] =>
  variants.map((v) => ({
    sku: v.sku,
    values: v.values,
    cost: centsToInput(v.cost_cents, lang),
    rule: ruleValues(v.pricing, 'inherit', lang),
    inventory_item_id: v.inventory_item_id ?? '',
    active: v.active,
  }));

/** Attributes able to tell variants apart. */
export const canBeAxis = (a: Pick<Attribute, 'type'>) =>
  a.type === 'enum' || a.type === 'text' || a.type === 'number';

/** Axes of the article its categories still have, in their order on the article. */
export const axesOf = (v: Pick<VariantState, 'variant_axes'>, schema: readonly Attribute[]) =>
  v.variant_axes.flatMap((key) => schema.find((a) => a.key === key) ?? []);

/** Values offered on an axis: those of the article or of its category, then the ones in use. */
export function axisValues(v: Pick<VariantState, 'options' | 'variants'>, a: Attribute): string[] {
  const used = v.variants.map((x) => x.values[a.key] ?? '').filter(Boolean);
  return [...new Set([...(v.options[a.key] ?? a.options ?? []), ...used])];
}

/** Identifies a combination of axis values. */
export const comboKey = (axes: readonly Attribute[], values: Record<string, string>) =>
  axes.map((a) => values[a.key] ?? '').join('\u0000');

/** Every combination of the values of the axes. */
export function combinations(
  axes: readonly Attribute[],
  valuesOf: (a: Attribute) => readonly string[],
): Record<string, string>[] {
  return axes.reduce<Record<string, string>[]>(
    (all, a) => all.flatMap((c) => valuesOf(a).map((value) => ({ ...c, [a.key]: value }))),
    axes.length > 0 ? [{}] : [],
  );
}

const skuPart = (text: string) =>
  text
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toUpperCase()
    .replace(/[^A-Z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');

/** SKU of a new variant, from the article and its values ("SWEAT" + white, L → "SWEAT-BLANC-L"). */
export function variantSku(
  { sku, name }: Pick<VariantState, 'sku' | 'name'>,
  values: readonly string[],
  taken: ReadonlySet<string>,
): string {
  const base = sku.trim().toUpperCase() || skuPart(name).slice(0, 20);
  const full = [base, ...values.map(skuPart)].filter(Boolean).join('-').slice(0, MAX_SKU) || 'VAR';
  let out = full;
  for (let n = 2; taken.has(out); n++) out = `${full.slice(0, MAX_SKU - 1 - `${n}`.length)}-${n}`;
  return out;
}

/** Adds the combinations of `combos` that do not exist yet, in the order of the axis values. */
export function addVariants(
  v: VariantState,
  axes: readonly Attribute[],
  combos: readonly Record<string, string>[],
): VariantValues[] {
  const known = new Set(v.variants.map((x) => comboKey(axes, x.values)));
  const taken = new Set([v.sku, ...v.variants.map((x) => x.sku)]);
  const added = combos
    .filter((values) => !known.has(comboKey(axes, values)))
    .map((values): VariantValues => {
      const sku = variantSku(
        v,
        axes.map((a) => values[a.key] ?? ''),
        taken,
      );
      taken.add(sku);
      const rule: RuleValues = { mode: 'inherit', value: '' };
      return { sku, values, cost: '', rule, inventory_item_id: '', active: true };
    });
  const order = new Map(
    combinations(axes, (a) => axisValues(v, a)).map((c, i) => [comboKey(axes, c), i]),
  );
  const rank = (x: VariantValues) => order.get(comboKey(axes, x.values)) ?? order.size;
  return [...v.variants, ...added].sort((a, b) => rank(a) - rank(b));
}

/** Choices sent for the article: those of the enum axes that differ from its category. */
export function optionsInput(v: VariantState, schema: readonly Attribute[]) {
  return Object.fromEntries(
    axesOf(v, schema)
      .filter((a) => a.type === 'enum')
      .map((a) => [a.key, axisValues(v, a)] as const)
      .filter(([key, values]) => {
        const preset = schema.find((a) => a.key === key)?.options ?? [];
        return JSON.stringify(values) !== JSON.stringify(preset);
      }),
  );
}

/** Variants to send. Problems go to `errors`. */
export function variantsInput(
  v: VariantState,
  schema: readonly Attribute[],
  errors: FieldErrors,
): VariantInput[] {
  const axes = axesOf(v, schema);
  // A category without the attributes of the variants cannot have them.
  if (axes.length === 0) return [];
  if (v.variants.length > MAX_VARIANTS) errors.variants = 'count';
  const skus = new Set([v.sku.trim().toUpperCase()].filter(Boolean));
  return v.variants.map((x, i) => {
    const at = `variants[${i}].`;
    const sku = x.sku.trim().toUpperCase();
    if (!SKU_RE.test(sku)) errors[`${at}sku`] = sku ? 'sku_format' : 'required';
    else if (skus.has(sku)) errors[`${at}sku`] = 'duplicate';
    skus.add(sku);
    const cost = x.cost.trim() ? parseMoney(x.cost) : undefined;
    if (x.cost.trim() && cost === undefined) errors[`${at}cost_cents`] = 'amount';
    const values: Record<string, string> = {};
    for (const a of axes) {
      const value = (x.values[a.key] ?? '').trim();
      const code = value ? checkAttribute({ ...a, options: axisValues(v, a) }, value) : 'required';
      if (code) errors[`${at}values.${a.key}`] = code;
      values[a.key] = a.type === 'number' ? value.replace(',', '.') : value;
    }
    return {
      sku,
      values,
      ...(cost !== undefined && { cost_cents: cost }),
      pricing: ruleInput(x.rule, `${at}pricing.`, errors),
      ...(x.inventory_item_id && { inventory_item_id: x.inventory_item_id }),
      active: x.active,
    };
  });
}
