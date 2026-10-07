import { describe, expect, it } from 'vitest';
import {
  centsToInput,
  computeTotals,
  formatMoney,
  formatQuantity,
  formatRate,
  lineNet,
  parseMoney,
  parsePercent,
  parseQuantity,
  percentToInput,
  quantityToInput,
  roundDiv,
  vatOf,
} from './money';

const nbsp = (s: string) => s.replace(/[  ]/g, ' ');

describe('money formatting', () => {
  it('formats cents, rates and quantities in French and English', () => {
    expect(nbsp(formatMoney(123450))).toBe('1 234,50 €');
    expect(formatMoney(-1250, 'en')).toBe('-€12.50');
    expect(nbsp(formatRate(550))).toBe('5,5 %');
    expect(formatRate(2000, 'en')).toBe('20%');
    expect(formatQuantity(2500)).toBe('2,5');
    expect(formatQuantity(1000, 'en')).toBe('1');
  });

  it('converts values for inputs', () => {
    expect(centsToInput(1250)).toBe('12,50');
    expect(centsToInput(1250, 'en')).toBe('12.50');
    expect(centsToInput(undefined)).toBe('');
    expect(quantityToInput(2500)).toBe('2,5');
    expect(quantityToInput(2500, 'en')).toBe('2.5');
    expect(quantityToInput(undefined)).toBe('');
    expect(percentToInput(1250)).toBe('12,5');
    expect(percentToInput(1250, 'en')).toBe('12.5');
    expect(percentToInput(0)).toBe('');
  });
});

describe('money parsing', () => {
  it('parses euros into cents', () => {
    expect(parseMoney('12,5')).toBe(1250);
    expect(parseMoney(' 1 234,56 € ')).toBe(123456);
    expect(parseMoney('0')).toBe(0);
    expect(parseMoney('1.234')).toBeUndefined();
    expect(parseMoney('-3')).toBeUndefined();
    expect(parseMoney('abc')).toBeUndefined();
  });

  it('parses quantities into milli-units and percentages into basis points', () => {
    expect(parseQuantity('2,5')).toBe(2500);
    expect(parseQuantity('0,001')).toBe(1);
    expect(parseQuantity('1,0001')).toBeUndefined();
    expect(parsePercent('12,5 %')).toBe(1250);
    expect(parsePercent('100')).toBe(10000);
    expect(parsePercent('101')).toBeUndefined();
  });
});

describe('totals', () => {
  it('rounds half away from zero', () => {
    expect(roundDiv(5n, 2n)).toBe(3);
    expect(roundDiv(-5n, 2n)).toBe(-3);
    expect(roundDiv(4n, 3n)).toBe(1);
  });

  it('computes line nets with quantity in milli-units and discount', () => {
    expect(lineNet({ quantity: 2500, unit_price_cents: 1000, vat_rate_bp: 2000 })).toBe(2500);
    expect(
      lineNet({ quantity: 1000, unit_price_cents: 999, vat_rate_bp: 2000, discount_bp: 1000 }),
    ).toBe(899);
    expect(vatOf(1005, 550)).toBe(55);
  });

  it('computes VAT once per rate on the sum of the line nets', () => {
    const t = computeTotals([
      { quantity: 1000, unit_price_cents: 333, vat_rate_bp: 2000 },
      { quantity: 1000, unit_price_cents: 333, vat_rate_bp: 2000 },
      { quantity: 1000, unit_price_cents: 1000, vat_rate_bp: 550 },
      { quantity: 1000, unit_price_cents: 500, vat_rate_bp: 0 },
    ]);
    expect(t.breakdown).toEqual([
      { rate_bp: 2000, base_cents: 666, vat_cents: 133 },
      { rate_bp: 550, base_cents: 1000, vat_cents: 55 },
      { rate_bp: 0, base_cents: 500, vat_cents: 0 },
    ]);
    expect(t).toMatchObject({ net_cents: 2166, vat_cents: 188, gross_cents: 2354 });
    expect(computeTotals([])).toEqual({
      net_cents: 0,
      vat_cents: 0,
      gross_cents: 0,
      breakdown: [],
    });
  });
});
