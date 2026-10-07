/** Money helpers: integer cents (EUR), milli-unit quantities and basis-point rates. */

/** VAT rates accepted by the finance service, in basis points. */
export const VAT_RATES = [2000, 1000, 550, 210, 0] as const;
export type VatRate = (typeof VAT_RATES)[number];

const FULL_BP = 10_000n;
const MILLI = 1000n;

function locale(lang: string): string {
  return lang.startsWith('en') ? 'en-GB' : 'fr-FR';
}

/** Formats an amount in euro cents (`fr-FR` by default, e.g. "1 234,50 €"). */
export function formatMoney(cents: number, lang = 'fr'): string {
  return new Intl.NumberFormat(locale(lang), { style: 'currency', currency: 'EUR' }).format(
    cents / 100,
  );
}

/** Formats a rate in basis points as a percentage ("20 %", "5,5 %"). */
export function formatRate(bp: number, lang = 'fr'): string {
  return new Intl.NumberFormat(locale(lang), {
    style: 'percent',
    maximumFractionDigits: 2,
  }).format(bp / 10_000);
}

/** Formats a milli-unit quantity ("2,5"). */
export function formatQuantity(milli: number, lang = 'fr'): string {
  return new Intl.NumberFormat(locale(lang), { maximumFractionDigits: 3 }).format(milli / 1000);
}

function parseDecimal(value: string, decimals: number): number | undefined {
  const s = value
    .trim()
    .replace(/[\s  ]/g, '')
    .replace(',', '.');
  const re = new RegExp(`^\\d+(\\.\\d{1,${decimals}})?$`);
  if (!re.test(s)) return undefined;
  const [int = '0', frac = ''] = s.split('.');
  return Number(int) * 10 ** decimals + Number(frac.padEnd(decimals, '0') || '0');
}

/** Parses a positive euro amount ("12,50") into cents; undefined when invalid. */
export function parseMoney(value: string): number | undefined {
  return parseDecimal(value.replace('€', ''), 2);
}

/** Parses a quantity ("2,5") into milli-units; undefined when invalid. */
export function parseQuantity(value: string): number | undefined {
  return parseDecimal(value, 3);
}

/** Parses a percentage ("12,5") into basis points; undefined when invalid or above 100 %. */
export function parsePercent(value: string): number | undefined {
  const bp = parseDecimal(value.replace('%', ''), 2);
  return bp !== undefined && bp <= 10_000 ? bp : undefined;
}

/** Euro string of cents for an input ("12,50" in French). */
export function centsToInput(cents: number | undefined, lang = 'fr'): string {
  if (cents === undefined) return '';
  const s = (cents / 100).toFixed(2);
  return lang.startsWith('en') ? s : s.replace('.', ',');
}

/** Decimal string of a milli-unit quantity for an input. */
export function quantityToInput(milli: number | undefined, lang = 'fr'): string {
  if (milli === undefined) return '';
  const s = String(milli / 1000);
  return lang.startsWith('en') ? s : s.replace('.', ',');
}

/** Percentage string of basis points for an input. */
export function percentToInput(bp: number | undefined, lang = 'fr'): string {
  if (!bp) return '';
  const s = String(bp / 100);
  return lang.startsWith('en') ? s : s.replace('.', ',');
}

/** `num / den` rounded half away from zero (den > 0). */
export function roundDiv(num: bigint, den: bigint): number {
  let q = num / den;
  const r = num % den;
  const twice = (r < 0n ? -r : r) * 2n;
  if (twice >= den) q += num < 0n ? -1n : 1n;
  return Number(q);
}

/** Amount fields of a document line. */
export interface LineAmounts {
  quantity: number;
  unit_price_cents: number;
  vat_rate_bp: number;
  discount_bp?: number;
}

/** Line net: quantity × unit price × (1 − discount), rounded to the cent. */
export function lineNet(l: LineAmounts): number {
  const num =
    BigInt(l.quantity) * BigInt(l.unit_price_cents) * (FULL_BP - BigInt(l.discount_bp ?? 0));
  return roundDiv(num, MILLI * FULL_BP);
}

/** `base × rate`, rounded to the cent. */
export function vatOf(base: number, rateBp: number): number {
  return roundDiv(BigInt(base) * BigInt(rateBp), FULL_BP);
}

export interface RateTotal {
  rate_bp: number;
  base_cents: number;
  vat_cents: number;
}

export interface Totals {
  net_cents: number;
  vat_cents: number;
  gross_cents: number;
  breakdown: RateTotal[];
}

/**
 * Mirrors the server computation (preview only, server totals are authoritative): VAT is
 * computed once per rate on the sum of the line nets, breakdown by decreasing rate.
 */
export function computeTotals(lines: readonly LineAmounts[]): Totals {
  const bases = new Map<number, number>();
  let net = 0;
  for (const l of lines) {
    const n = lineNet(l);
    bases.set(l.vat_rate_bp, (bases.get(l.vat_rate_bp) ?? 0) + n);
    net += n;
  }
  const breakdown = VAT_RATES.filter((r) => bases.has(r)).map((r) => {
    const base = bases.get(r) ?? 0;
    return { rate_bp: r, base_cents: base, vat_cents: vatOf(base, r) };
  });
  const vat = breakdown.reduce((s, b) => s + b.vat_cents, 0);
  return { net_cents: net, vat_cents: vat, gross_cents: net + vat, breakdown };
}
