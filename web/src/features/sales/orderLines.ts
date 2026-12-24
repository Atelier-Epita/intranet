import type { PersonalizationInput } from '../../api/personalizationTypes';
import type {
  OrderLine,
  OrderLineInput,
  Product,
  ProductKind,
  Sourcing,
  Variant,
} from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { centsToInput, parseMoney, parsePercent, percentToInput, roundDiv } from '../../lib/money';
import { depthFirst, type LinePlace, optionsOf, placesOf, type TreeLine } from '../lines/lineOrder';
import { type PersonalizationValue, valuesFrom } from '../lines/personalization';

const MAX_QUANTITY = 1_000_000;
const FULL_BP = 10_000;

export interface LineValues extends TreeLine {
  /** Existing line (kept by the server, with its invoiced amounts). */
  id?: string;
  product_id: string;
  category_id: string;
  /** Kind of the article picked in this form. */
  kind?: ProductKind;
  variant_sku: string;
  description: string;
  /** Per unit of the parent line for an option. */
  quantity: string;
  unit: string;
  /** Euros ("12,50"). */
  price: string;
  vat: string;
  /** Percentage ("10"). */
  discount: string;
  /** '' follows the catalogue (see `sourcingOf`). */
  sourcing: Sourcing | '';
  attributes: Record<string, string>;
  file_ids: string[];
  personalization: PersonalizationValue[];
  /** Already billed, at least in part: it stays under its parent. */
  invoiced?: boolean;
  /** Catalogue price and VAT the line started from: only a change is sent as an override. */
  catalog_price?: number;
  catalog_vat?: number;
}

let counter = 0;
const lineKey = () => `l${++counter}`;

export function newLine(parent?: string): LineValues {
  return {
    key: lineKey(),
    parent,
    product_id: '',
    category_id: '',
    variant_sku: '',
    description: '',
    quantity: '1',
    unit: '',
    price: '',
    vat: '2000',
    discount: '',
    sourcing: parent ? '' : 'service_only',
    attributes: {},
    file_ids: [],
    personalization: [],
  };
}

/** Sourcing of a line: its own, else the one of its category, else by kind (as the server does). */
export function sourcingOf(
  line: Pick<LineValues, 'sourcing' | 'kind'>,
  categoryDefault: Sourcing | '' | undefined,
): Sourcing {
  return line.sourcing || categoryDefault || (line.kind === 'good' ? 'resold' : 'service_only');
}

/** Price of a catalogue product, or of its variant. */
export function catalogPrice(p: Product, variantSku: string): number {
  const v = p.variants.find((x) => x.sku === variantSku);
  return v?.price_cents ?? p.price_cents;
}

/** Something to sell: an article, or one of its variants (its SKU; '' without variants). */
export interface Article {
  id: string;
  product: Product;
  variant: string;
}

/** One entry for each variant on sale of the articles. */
export const articlesOf = (products: readonly Product[]): Article[] =>
  products.flatMap((product) => {
    const variants = product.variants.filter((v) => v.active).map((v) => v.sku);
    return (variants.length > 0 ? variants : ['']).map((variant) => ({
      id: `${product.id}/${variant}`,
      product,
      variant,
    }));
  });

/** Values of a variant ("S / Blue"). */
export const variantLabel = (v: Variant) => Object.values(v.values).join(' / ') || v.sku;

/** Lowest price on sale of an article, and whether its variants have several. */
export function priceFrom(p: Product): { cents: number; several: boolean } {
  const prices = p.variants.filter((v) => v.active).map((v) => v.price_cents);
  if (prices.length === 0) return { cents: p.price_cents, several: false };
  const cents = Math.min(...prices);
  return { cents, several: prices.some((x) => x !== cents) };
}

/** Name of an article with its variant ("Name — S / Blue"). */
export function articleName(p: Product, variantSku: string): string {
  const v = p.variants.find((x) => x.sku === variantSku);
  return v ? `${p.name} — ${variantLabel(v)}` : p.name;
}

/** Line started from a catalogue product (the first active variant is preselected). */
export function lineFromProduct(p: Product, current: LineValues, lang = 'fr'): LineValues {
  const variant = p.variants.find((v) => v.active)?.sku ?? '';
  const price = catalogPrice(p, variant);
  return {
    ...current,
    product_id: p.id,
    category_id: p.category_id,
    kind: p.kind,
    variant_sku: variant,
    description: p.name,
    unit: p.unit,
    price: centsToInput(price, lang),
    vat: String(p.vat_rate_bp),
    sourcing: '',
    attributes: {},
    personalization: p.id === current.product_id ? current.personalization : [],
    catalog_price: price,
    catalog_vat: p.vat_rate_bp,
  };
}

/** Changes the variant of a catalogue line, following the catalogue price when it was not edited. */
export function withVariant(p: Product, line: LineValues, variantSku: string, lang = 'fr') {
  const was = centsToInput(line.catalog_price, lang);
  const price = catalogPrice(p, variantSku);
  return {
    ...line,
    variant_sku: variantSku,
    price: line.price === was ? centsToInput(price, lang) : line.price,
    catalog_price: price,
  };
}

/** Amount excluding VAT of a line (same rounding as the server). */
export function lineTotal(quantity: number, unitCents: number, discountBp: number): number {
  return roundDiv(
    BigInt(quantity) * BigInt(unitCents) * BigInt(FULL_BP - discountBp),
    BigInt(FULL_BP),
  );
}

export interface LineAmount {
  /** Units for the whole order; an option follows its parent. */
  quantity: number;
  net: number;
  /** With the options below. */
  total: number;
}

/** Live amounts of the valid lines, by key; a line without a valid parent has none. */
export function lineAmounts(
  lines: readonly LineValues[],
  isSupplied: (line: LineValues) => boolean,
): Map<string, LineAmount> {
  const out = new Map<string, LineAmount>();
  const ordered = depthFirst(lines);
  for (const line of ordered) {
    const above = line.parent ? out.get(line.parent)?.quantity : 1;
    const own = Number(line.quantity.trim());
    const price = isSupplied(line) ? 0 : parseMoney(line.price);
    if (above === undefined || price === undefined || !Number.isInteger(own) || own < 1) continue;
    const quantity = above * own;
    const discount = isSupplied(line) ? 0 : (parsePercent(line.discount) ?? 0);
    if (!Number.isSafeInteger(quantity)) continue;
    const net = lineTotal(quantity, price, discount);
    out.set(line.key, { quantity, net, total: net });
  }
  for (const line of ordered.toReversed()) {
    const amount = out.get(line.key);
    const parent = line.parent && out.get(line.parent);
    if (amount && parent) parent.total += amount.total;
  }
  return out;
}

/** True for a component of a bundle, which the server makes again at each save. */
export const isComponent = (l: Pick<OrderLine, 'kind' | 'parent_line_id'>) =>
  l.kind === 'component' || (!l.kind && Boolean(l.parent_line_id));

/** Form lines of an order; the components of the bundles are left out. */
export function linesFromOrder(lines: readonly OrderLine[], lang = 'fr'): LineValues[] {
  const kept = lines.filter((l) => !isComponent(l));
  const keys = new Map(kept.map((l) => [l.id, lineKey()]));
  return kept.map((l) => ({
    key: keys.get(l.id) ?? '',
    parent: l.parent_line_id && keys.get(l.parent_line_id),
    id: l.id,
    product_id: l.product_id ?? '',
    category_id: l.category_id ?? '',
    variant_sku: l.variant_sku ?? '',
    description: l.description,
    quantity: String((l.parent_line_id && l.per_parent) || l.quantity),
    unit: l.unit ?? '',
    price: centsToInput(l.unit_price_cents, lang),
    vat: String(l.vat_rate_bp),
    discount: percentToInput(l.discount_bp, lang),
    sourcing: l.sourcing,
    attributes: l.attributes ?? {},
    file_ids: l.file_ids ?? [],
    personalization: valuesFrom(l.personalization),
    invoiced: l.invoiced_quantity > 0,
  }));
}

/** Field error prefix of a line, as the server writes it: `lines[0].options[1]`. */
export const errorPath = (path: readonly number[]) =>
  path.map((n, i) => (i === 0 ? `lines[${n}]` : `options[${n}]`)).join('.');

/** What only a saved order knows. */
export interface SavedRefs {
  /** Line IDs by form key. */
  lines?: ReadonlyMap<string, string>;
  /** Stored file IDs of the files picked in the form. */
  files?: ReadonlyMap<string, string>;
}

/** Filled fields; the files not stored yet are left out. */
function personalizationInput(values: readonly PersonalizationValue[], saved: SavedRefs) {
  return values.flatMap((v): PersonalizationInput[] => {
    if (v.type === 'text') return v.text.trim() ? [{ key: v.key, text: v.text.trim() }] : [];
    const ids = v.files.flatMap((f) => (f.file ? (saved.files?.get(f.id) ?? []) : f.id));
    return ids.length > 0 ? [{ key: v.key, file_ids: ids }] : [];
  });
}

/** Builds the nested input of the lines, recording the errors under the keys of the server. */
export function linesInput(
  lines: readonly LineValues[],
  errors: FieldErrors,
  saved: SavedRefs = {},
): OrderLineInput[] {
  const places = new Map(placesOf(lines).map((p) => [p.line.key, p]));
  const build = ({ line, path }: LinePlace<LineValues>): OrderLineInput => {
    const input = lineInput(line, `${errorPath(path)}.`, errors, saved);
    const options = optionsOf(lines, line.key).flatMap((o) => places.get(o.key) ?? []);
    if (options.length > 0) input.options = options.map(build);
    return input;
  };
  return [...places.values()].filter((p) => p.path.length === 1).map(build);
}

function lineInput(
  l: LineValues,
  at: string,
  errors: FieldErrors,
  saved: SavedRefs,
): OrderLineInput {
  const quantity = Number(l.quantity.trim());
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > MAX_QUANTITY) {
    errors[`${at}quantity`] = 'quantity_range';
  }
  const price = l.price.trim() ? parseMoney(l.price) : undefined;
  if (l.price.trim() && price === undefined) errors[`${at}unit_price_cents`] = 'amount';
  if (!l.product_id && !l.description.trim()) errors[`${at}description`] = 'required';
  if (!l.product_id && price === undefined && !errors[`${at}unit_price_cents`]) {
    errors[`${at}unit_price_cents`] = 'required';
  }
  const discount = l.discount.trim() ? parsePercent(l.discount) : 0;
  if (discount === undefined) errors[`${at}discount_bp`] = 'percent';
  const vat = Number(l.vat);
  const personalization = personalizationInput(l.personalization, saved);
  const id = l.id ?? saved.lines?.get(l.key);
  return {
    quantity,
    discount_bp: discount ?? 0,
    attributes: l.attributes,
    file_ids: l.file_ids,
    description: l.description.trim(),
    unit: l.unit.trim(),
    ...(id && { id }),
    ...(l.sourcing && { sourcing: l.sourcing }),
    ...(l.product_id && { product_id: l.product_id }),
    ...(l.variant_sku && { variant_sku: l.variant_sku }),
    // Catalogue lines send an override only when it differs from the catalogue.
    ...(price !== undefined &&
      (!l.product_id || price !== l.catalog_price) && { unit_price_cents: price }),
    ...((!l.product_id || vat !== l.catalog_vat) && { vat_rate_bp: vat }),
    ...(personalization.length > 0 && { personalization }),
  };
}
