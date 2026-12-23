import type { Line } from '../../api/financeTypes';
import type { Personalization } from '../../api/personalizationTypes';
import type { Product } from '../../api/salesTypes';
import { centsToInput, parseQuantity, quantityToInput } from '../../lib/money';
import { ulid } from '../../lib/ulid';
import { depthFirst, subtreeOf } from '../lines/lineOrder';
import { isFilled, type PersonalizationValue } from '../lines/personalization';
import { type Article, articleName, catalogPrice } from '../sales/orderLines';
import { type LineRow, rowsToLines } from './lineRows';

const LARGEST = 1_000_000_000;

/** What a line takes from an article of the catalogue, or from one of its variants. */
export function rowFromProduct(product: Product, variant: string, lang = 'fr'): Partial<LineRow> {
  return {
    productId: product.id,
    categoryId: product.category_id,
    description: articleName(product, variant),
    unit: product.unit,
    unitPrice: centsToInput(catalogPrice(product, variant), lang),
    vatRate: product.vat_rate_bp,
  };
}

/** Options below the lines of `quantities` brought to their parent's quantity times their ratio. */
function scaleOptions(
  rows: readonly LineRow[],
  quantities: Map<string, number>,
  lang: string,
): LineRow[] {
  const next = new Map<string, LineRow>();
  for (const row of depthFirst(rows)) {
    const above = row.parent ? quantities.get(row.parent) : undefined;
    if (quantities.has(row.key) || !above || !row.ratio) continue;
    const quantity = Math.min(Math.max(1, Math.round(above * row.ratio)), LARGEST);
    quantities.set(row.key, quantity);
    next.set(row.key, { ...row, quantity: quantityToInput(quantity, lang) });
  }
  return rows.map((r) => next.get(r.key) ?? r);
}

/** Changes the quantity of a line; the ones of its options follow in proportion. */
export function withQuantity(
  rows: readonly LineRow[],
  key: string,
  text: string,
  lang = 'fr',
): LineRow[] {
  const typed = parseQuantity(text);
  const row = rows.find((r) => r.key === key);
  const parent = parseQuantity(rows.find((r) => r.key === row?.parent)?.quantity ?? '');
  const changed = rows.map((r) =>
    r.key === key ? { ...r, quantity: text, ratio: typed && parent ? typed / parent : r.ratio } : r,
  );
  return typed ? scaleOptions(changed, new Map([[key, typed]]), lang) : changed;
}

/** Quantities after a move: an option put under another line follows it, with its own options. */
export function followParents(
  before: readonly LineRow[],
  moved: readonly LineRow[],
  lang = 'fr',
): LineRow[] {
  const parents = new Map(before.map((r) => [r.key, r.parent]));
  let rows = [...moved];
  for (const { key, parent } of depthFirst(moved)) {
    if (parents.get(key) === parent) continue;
    rows = rows.map((r) =>
      r.key === key ? { ...r, ratio: parent ? (r.ratio ?? 1) : undefined } : r,
    );
    const above = parseQuantity(rows.find((r) => r.key === parent)?.quantity ?? '');
    if (!parent || !above) continue;
    // Only the moved line: the other options of its parent keep what was typed.
    const below = subtreeOf(rows, key);
    const scaled = scaleOptions(
      rows.filter((r) => below.has(r.key) || r.key === parent),
      new Map([[parent, above]]),
      lang,
    );
    const byKey = new Map(scaled.map((r) => [r.key, r]));
    rows = rows.map((r) => byKey.get(r.key) ?? r);
  }
  return rows;
}

/** Option of `parent` started from an article: one for each unit. */
export function optionRow(
  blank: LineRow,
  parent: LineRow,
  { product, variant }: Article,
  lang = 'fr',
): LineRow {
  return {
    ...blank,
    ...rowFromProduct(product, variant, lang),
    parent: parent.key,
    quantity: parent.quantity,
    ratio: 1,
  };
}

const personalizationOf = (values: readonly PersonalizationValue[]): Personalization[] =>
  values.filter(isFilled).map((v) => ({
    key: v.key,
    label: v.label,
    type: v.type,
    ...(v.type === 'text'
      ? { text: v.text.trim() }
      : { files: v.files.map(({ file: _, ...stored }) => stored) }),
  }));

/** Validates the lines of a quote or an invoice, with their options and personalisation. */
export function documentLines(rows: readonly LineRow[]): ReturnType<typeof rowsToLines> {
  const ordered = depthFirst(rows);
  const { lines, errors } = rowsToLines(ordered);
  const keys = new Set(ordered.map((r) => r.key));
  const parents = new Set(ordered.map((r) => r.parent));
  // A new line gets its ID here when its options have to name it.
  const ids = new Map(
    ordered.map((r) => [r.key, r.id ?? (parents.has(r.key) ? ulid() : undefined)]),
  );
  return {
    errors,
    lines: lines.map((line, i): Line => {
      const row = ordered[i];
      if (!row) return line;
      const id = ids.get(row.key);
      const parent = row.parent && keys.has(row.parent) ? ids.get(row.parent) : undefined;
      const personalization = personalizationOf(row.personalization ?? []);
      return {
        ...line,
        ...(id && { id }),
        ...(parent && { parent_id: parent }),
        ...(row.productId && { product_id: row.productId }),
        ...(row.orderLineId && { order_line_id: row.orderLineId }),
        ...(personalization.length > 0 && { personalization }),
      };
    }),
  };
}
