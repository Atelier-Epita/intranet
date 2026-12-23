import type { Line } from '../../api/financeTypes';
import {
  centsToInput,
  computeTotals,
  type LineAmounts,
  lineNet,
  parseMoney,
  parsePercent,
  parseQuantity,
  percentToInput,
  quantityToInput,
  type Totals,
} from '../../lib/money';
import { type PersonalizationValue, valuesFrom } from '../lines/personalization';

/** Editable line: amounts kept as typed text until validation. */
export interface LineRow {
  key: string;
  description: string;
  quantity: string;
  unit: string;
  unitPrice: string;
  vatRate: number;
  discount: string;
  /** Inventory item (purchase lines). */
  itemId?: string;
  /** Catalogue product the line was started from (quotes, invoices). */
  productId?: string;
  /** Category of the product picked in this form. */
  categoryId?: string;
  /** Server ID. */
  id?: string;
  /** Key of the line it is an option of (quotes, invoices). */
  parent?: string;
  /** Units of an option for one unit of its parent: its quantity follows. */
  ratio?: number;
  orderLineId?: string;
  personalization?: PersonalizationValue[];
  /** Deduction line: the quantity is typed positive and sent negative. */
  adjustment?: boolean;
}

/** Trimmed text, undefined when blank. */
export const opt = (text: string) => text.trim() || undefined;

let seq = 0;
const nextKey = () => `line-${++seq}`;

/** A blank line (1 unit, 20 % VAT). */
export function emptyRow(lang = 'fr'): LineRow {
  return {
    key: nextKey(),
    description: '',
    quantity: quantityToInput(1000, lang),
    unit: '',
    unitPrice: '',
    vatRate: 2000,
    discount: '',
  };
}

/** Rows of saved lines. */
export function rowsFromLines(
  lines: readonly (Line & { item_id?: string; id?: string })[] | undefined,
  lang = 'fr',
): LineRow[] {
  const keys = new Map((lines ?? []).map((l) => [l.id, nextKey()]));
  const byId = new Map((lines ?? []).map((l) => [l.id, l]));
  return (lines ?? []).map((l) => {
    const above = l.parent_id ? byId.get(l.parent_id) : undefined;
    return {
      key: (l.id && keys.get(l.id)) || nextKey(),
      description: l.description,
      quantity: quantityToInput(Math.abs(l.quantity), lang),
      unit: l.unit ?? '',
      unitPrice: centsToInput(l.unit_price_cents, lang),
      vatRate: l.vat_rate_bp,
      discount: percentToInput(l.discount_bp, lang),
      itemId: l.item_id,
      id: l.id,
      ...(l.product_id && { productId: l.product_id }),
      ...(above && {
        parent: keys.get(above.id),
        ratio: above.quantity ? l.quantity / above.quantity : undefined,
      }),
      ...(l.order_line_id && { orderLineId: l.order_line_id }),
      ...(l.personalization?.length && { personalization: valuesFrom(l.personalization) }),
      ...(l.kind === 'adjustment' ? { adjustment: true } : {}),
    };
  });
}

/** Parsed amounts of a row, undefined while a field is invalid. */
export function rowAmounts(row: LineRow): LineAmounts | undefined {
  const quantity = parseQuantity(row.quantity);
  const price = parseMoney(row.unitPrice);
  const discount = row.discount.trim() === '' ? 0 : parsePercent(row.discount);
  if (!quantity || price === undefined || discount === undefined) return undefined;
  if (row.adjustment)
    return { quantity: -quantity, unit_price_cents: price, vat_rate_bp: row.vatRate };
  return { quantity, unit_price_cents: price, vat_rate_bp: row.vatRate, discount_bp: discount };
}

/** Net of a row (undefined while invalid). */
export function rowNet(row: LineRow): number | undefined {
  const a = rowAmounts(row);
  return a ? lineNet(a) : undefined;
}

/** Live totals preview of the valid rows (server totals stay authoritative). */
export function previewTotals(rows: readonly LineRow[]): Totals {
  return computeTotals(rows.map(rowAmounts).filter((a): a is LineAmounts => a !== undefined));
}

/** Validates rows; errors use the server keys (`lines[2].quantity`). */
export function rowsToLines(rows: readonly LineRow[]): {
  lines: (Line & { item_id?: string })[];
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const lines = rows.map((row, i) => {
    const key = `lines[${i}].`;
    const quantity = parseQuantity(row.quantity);
    const price = parseMoney(row.unitPrice);
    const discount = row.discount.trim() === '' ? 0 : parsePercent(row.discount);
    if (!row.description.trim()) errors[`${key}description`] = 'required';
    if (!quantity) errors[`${key}quantity`] = 'quantity';
    if (price === undefined) errors[`${key}unit_price_cents`] = 'amount';
    if (discount === undefined) errors[`${key}discount_bp`] = 'percent';
    if (row.unit.trim().length > 16) errors[`${key}unit`] = 'max';
    const line: Line & { item_id?: string } = {
      description: row.description.trim(),
      quantity: quantity ?? 0,
      unit: opt(row.unit),
      unit_price_cents: price ?? 0,
      vat_rate_bp: row.vatRate,
      discount_bp: discount ?? 0,
      ...(row.itemId ? { item_id: row.itemId } : {}),
    };
    if (row.adjustment) {
      line.kind = 'adjustment';
      line.quantity = -line.quantity;
      line.discount_bp = 0;
    }
    return line;
  });
  return { lines, errors };
}
