import { describe, expect, it } from 'vitest';
import { promotion } from '../../test/salesFixtures';
import { promotionInput, promotionValues, toggleId } from './promotionForm';

describe('promotionValues', () => {
  it('starts from sensible defaults', () => {
    expect(promotionValues()).toMatchObject({
      kind: 'percent',
      scope: 'order',
      stacking: 'cumulative',
      active: true,
      value: '',
    });
  });

  it('formats a stored promotion for the form', () => {
    expect(promotionValues(promotion({ value: 1250 }), 'fr').value).toBe('12,5');
    expect(
      promotionValues(promotion({ kind: 'fixed', value: 500, min_order_cents: 5000 }), 'fr'),
    ).toMatchObject({ value: '5,00', min_order: '50,00' });
    expect(promotionValues(promotion({ kind: 'fixed', value: 500 }), 'en').value).toBe('5.00');
  });
});

describe('promotionInput', () => {
  const base = () => ({ ...promotionValues(), name: ' Rentrée ', code: 'rentree', value: '10' });

  it('converts a percentage promotion', () => {
    expect(promotionInput(base()).input).toEqual({
      name: 'Rentrée',
      description: '',
      code: 'RENTREE',
      kind: 'percent',
      value: 1000,
      scope: 'order',
      product_ids: [],
      category_ids: [],
      starts_on: '',
      ends_on: '',
      min_order_cents: 0,
      stacking: 'cumulative',
      active: true,
    });
  });

  it('converts a fixed amount with a minimum and targets only the active scope', () => {
    const { input } = promotionInput({
      ...base(),
      kind: 'fixed',
      value: '5,50',
      min_order: '40',
      scope: 'product',
      product_ids: ['P1'],
      category_ids: ['C1'],
    });
    expect(input).toMatchObject({
      value: 550,
      min_order_cents: 4000,
      product_ids: ['P1'],
      category_ids: [],
    });
  });

  it('reports every invalid field', () => {
    expect(
      promotionInput({
        ...base(),
        name: ' ',
        code: 'a',
        value: '150',
        min_order: 'x',
        starts_on: '2026-05-02',
        ends_on: '2026-05-01',
        scope: 'category',
      }).errors,
    ).toEqual({
      name: 'required',
      code: 'code_format',
      value: 'percent',
      min_order: 'amount',
      ends_on: 'gtefield',
      category_ids: 'required',
    });
    expect(promotionInput({ ...base(), kind: 'fixed', value: '0' }).errors.value).toBe('amount');
    expect(promotionInput({ ...base(), scope: 'product' }).errors.product_ids).toBe('required');
    expect(promotionInput({ ...base(), starts_on: 'nope' }).errors.starts_on).toBe('date');
    expect(promotionInput({ ...base(), name: '' }).input).toBeUndefined();
  });
});

describe('toggleId', () => {
  it('adds and removes without duplicates', () => {
    expect(toggleId(['a'], 'b', true)).toEqual(['a', 'b']);
    expect(toggleId(['a', 'b'], 'b', true)).toEqual(['a', 'b']);
    expect(toggleId(['a', 'b'], 'a', false)).toEqual(['b']);
  });
});
