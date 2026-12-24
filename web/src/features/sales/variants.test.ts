import { describe, expect, it } from 'vitest';
import type { Attribute } from '../../api/salesTypes';
import { product, variant } from '../../test/salesFixtures';
import { priceFrom } from './orderLines';
import { axisChoices, sellable } from './variantChoice';
import { addVariants, combinations, type VariantState, variantSku } from './variantForm';

const colour: Attribute = {
  key: 'colour',
  label: 'Couleur',
  type: 'enum',
  required: false,
  options: ['Blanc', 'Bleu marine'],
};
const size: Attribute = { ...colour, key: 'size', label: 'Taille', options: ['L', 'XXXL'] };
const axes = [colour, size];
const state: VariantState = {
  sku: 'SWEAT',
  name: 'Sweat',
  variant_axes: ['colour', 'size'],
  options: {},
  variants: [],
};

describe('variants of the form', () => {
  it('creates the missing combinations in the order of the axes', () => {
    const all = combinations(axes, (a) => a.options ?? []);
    expect(all).toHaveLength(4);
    const last = addVariants(state, axes, all.slice(3));
    const every = addVariants({ ...state, variants: last }, axes, all);
    expect(every.map((v) => v.sku)).toEqual([
      'SWEAT-BLANC-L',
      'SWEAT-BLANC-XXXL',
      'SWEAT-BLEU-MARINE-L',
      'SWEAT-BLEU-MARINE-XXXL',
    ]);
    expect(combinations([], () => [])).toEqual([]);
  });

  it('makes unique SKUs within the limit', () => {
    const long = { sku: '', name: 'Écharpe à carreaux très longue' };
    const first = variantSku(long, ['Rouge foncé intense', 'L'], new Set());
    expect(first).toMatch(/^ECHARPE-A-CARREAUX/);
    expect(first.length).toBeLessThanOrEqual(40);
    const second = variantSku(long, ['Rouge foncé intense', 'L'], new Set([first]));
    expect(second).toMatch(/-2$/);
    expect(second.length).toBeLessThanOrEqual(40);
  });
});

describe('choice when selling', () => {
  const of = (c: string, s: string, active = true) =>
    variant({ sku: `${c}-${s}`, values: { colour: c, size: s }, active });
  const variants = [of('white', 'L'), of('white', 'XXXL'), of('navy', 'L'), of('red', 'S', false)];
  const keys = ['colour', 'size'];

  it('tells which values exist with the others and moves to the closest variant', () => {
    const colours = axisChoices(sellable(variants, ''), keys, 'colour', variants[1]);
    expect(colours).toMatchObject([
      { value: 'white', fits: true, variant: { sku: 'white-XXXL' } },
      { value: 'navy', fits: false, variant: { sku: 'navy-L' } },
    ]);
    const sizes = axisChoices(sellable(variants, ''), keys, 'size', variants[2]);
    expect(sizes.map((c) => [c.value, c.fits])).toEqual([
      ['L', true],
      ['XXXL', false],
    ]);
    expect(axisChoices(variants, keys, 'colour', undefined).every((c) => c.fits)).toBe(true);
  });

  it('keeps the variant of the line even when it is no longer on sale', () => {
    expect(sellable(variants, 'red-S')).toHaveLength(4);
    expect(sellable(variants, '')).toHaveLength(3);
  });

  it('gives the lowest price on sale', () => {
    const p = product({
      variants: [
        variant({ price_cents: 1812 }),
        variant({ price_cents: 1761 }),
        variant({ price_cents: 1, active: false }),
      ],
    });
    expect(priceFrom(p)).toEqual({ cents: 1761, several: true });
    expect(priceFrom(product({ variants: [] }))).toEqual({ cents: 1250, several: false });
  });
});
