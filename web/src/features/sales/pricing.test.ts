import { describe, expect, it } from 'vitest';
import type { PriceRule } from '../../api/salesTypes';
import { preview, ruleInput, ruleValues } from './pricing';

const inherit: PriceRule = { mode: 'inherit', value: 0 };
/** Sweat at 9.78 €, 10.07 € in XXXL, with 20 % of VAT not recovered. */
const sweat = (rule: PriceRule, xxxl: PriceRule = inherit) => ({
  price: 1500,
  cost: 978,
  costVat: 2000,
  rule,
  variants: [
    { rule: inherit, active: true },
    { cost: 1007, rule: xxxl, active: true },
  ],
});
const prices = (p: ReturnType<typeof preview>) => [p.price, ...p.variants.map((v) => v.price)];

describe('preview', () => {
  it('computes the same prices as the server', () => {
    expect(preview(sweat({ mode: 'fixed', value: 0 })).full).toBe(1174);
    expect(prices(preview(sweat({ mode: 'fixed', value: 0 })))).toEqual([1500, 1500, 1500]);
    expect(prices(preview(sweat({ mode: 'amount', value: 500 })))).toEqual([1674, 1674, 1708]);
    expect(prices(preview(sweat({ mode: 'percent', value: 5000 })))).toEqual([1761, 1761, 1812]);
    expect(prices(preview(sweat(inherit), { mode: 'amount', value: 100 }))).toEqual([
      1274, 1274, 1308,
    ]);
  });

  it('lets a variant have its own rule', () => {
    const p = sweat({ mode: 'fixed', value: 0 }, { mode: 'fixed', value: 1990 });
    expect(prices(preview(p))).toEqual([1500, 1500, 1990]);
    const added = sweat({ mode: 'fixed', value: 0 }, { mode: 'amount', value: 1000 });
    expect(prices(preview(added))).toEqual([1500, 1500, 2208]);
  });

  it('shows the lowest price when only the variants have a cost', () => {
    const p = { ...sweat({ mode: 'amount', value: 0 }), cost: undefined };
    expect(prices(preview(p))).toEqual([1208, undefined, 1208]);
  });
});

describe('rules', () => {
  it('goes from the API to the form and back', () => {
    for (const rule of [
      { mode: 'percent', value: 1250 },
      { mode: 'percent', value: 0 },
      { mode: 'amount', value: 300 },
      { mode: 'fixed', value: 1990 },
      inherit,
    ] as const) {
      const errors = {};
      expect(ruleInput(ruleValues(rule, 'inherit'), '', errors)).toEqual(rule);
      expect(errors).toEqual({});
    }
    expect(ruleValues(undefined, 'inherit')).toEqual({ mode: 'inherit', value: '' });
  });
});
