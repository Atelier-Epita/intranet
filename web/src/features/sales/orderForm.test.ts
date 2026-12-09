import { describe, expect, it } from 'vitest';
import { order, orderLine, product } from '../../test/salesFixtures';
import {
  catalogPrice,
  defaultSourcing,
  invoiceRequest,
  lineFromProduct,
  lineTotal,
  newLine,
  orderFieldErrors,
  orderInput,
  orderValues,
  toggleIndex,
  withVariant,
} from './orderForm';

const T = product({
  variants: [
    { sku: 'TS-01-S', values: { size: 'S' }, price_delta_cents: 0, active: true },
    { sku: 'TS-01-XL', values: { size: 'XL' }, price_delta_cents: 200, active: true },
  ],
});

describe('catalogue lines', () => {
  it('prices a variant and defaults the sourcing', () => {
    expect(catalogPrice(T, 'TS-01-XL')).toBe(1450);
    expect(catalogPrice(T, '')).toBe(1250);
    expect(defaultSourcing('good')).toBe('resold');
    expect(defaultSourcing('service')).toBe('service_only');
  });

  it('fills a line from a product and follows the variant price until edited', () => {
    const line = lineFromProduct(T, newLine(), 'fr');
    expect(line).toMatchObject({
      product_id: 'P1',
      variant_sku: 'TS-01-S',
      description: 'T-shirt brodé',
      price: '12,50',
      vat: '2000',
      sourcing: 'resold',
      catalog_price: 1250,
    });
    expect(withVariant(T, line, 'TS-01-XL', 'fr')).toMatchObject({
      price: '14,50',
      catalog_price: 1450,
    });
    expect(withVariant(T, { ...line, price: '10' }, 'TS-01-XL', 'fr').price).toBe('10');
  });

  it('computes a line total like the server', () => {
    expect(lineTotal(3, 1250, 0)).toBe(3750);
    expect(lineTotal(3, 1250, 1000)).toBe(3375);
    expect(lineTotal(1, 1, 5000)).toBe(1);
  });
});

describe('orderValues', () => {
  it('keeps top-level lines only and maps promotion lines to their index', () => {
    const o = order({
      lines: [
        orderLine({ id: 'L1', discount_bp: 500 }),
        orderLine({ id: 'L2', parent_line_id: 'L1', description: 'composant' }),
        orderLine({ id: 'L3', product_id: undefined, description: 'Libre' }),
      ],
      promotions: [
        {
          promotion_id: 'PR1',
          name: 'Rentrée',
          kind: 'percent',
          value: 1000,
          scope: 'line',
          stacking: 'cumulative',
          min_order_cents: 0,
          line_ids: ['L3'],
          cents: 100,
          allocations: [],
        },
      ],
    });
    const v = orderValues(o, 'fr');
    expect(v.lines.map((l) => l.id)).toEqual(['L1', 'L3']);
    expect(v.lines[0]).toMatchObject({ discount: '5', price: '12,50', quantity: '2' });
    expect(v.lines[1]?.product_id).toBe('');
    expect(v.promotions).toEqual([{ promotion_id: 'PR1', name: 'Rentrée', code: '', lines: [1] }]);
  });

  it('starts empty with the default site', () => {
    expect(orderValues(undefined, 'fr', 'paris')).toMatchObject({ site_id: 'paris', lines: [] });
  });
});

describe('orderInput', () => {
  const free = () => ({
    ...newLine(),
    description: ' Broderie ',
    quantity: '3',
    price: '8,50',
    discount: '10',
    attributes: { color: 'rouge' },
  });
  const values = () => ({
    ...orderValues(undefined, 'fr', 'paris'),
    customer_id: 'CU1',
    lines: [free()],
  });

  it('sends a free line with its price and VAT', () => {
    const { input } = orderInput(values(), { amend: false });
    expect(input?.lines[0]).toEqual({
      quantity: 3,
      discount_bp: 1000,
      sourcing: 'service_only',
      attributes: { color: 'rouge' },
      file_ids: [],
      description: 'Broderie',
      unit: '',
      unit_price_cents: 850,
      vat_rate_bp: 2000,
    });
    expect(input?.site_id).toBe('paris');
  });

  it('sends overrides of a catalogue line only when they differ', () => {
    const line = lineFromProduct(T, newLine(), 'fr');
    const same = orderInput(
      { ...values(), lines: [{ ...line, id: 'L9' }] },
      { amend: false },
    ).input;
    expect(same?.lines[0]).toMatchObject({ id: 'L9', product_id: 'P1', variant_sku: 'TS-01-S' });
    expect(same?.lines[0]).not.toHaveProperty('unit_price_cents');
    expect(same?.lines[0]).not.toHaveProperty('vat_rate_bp');
    const edited = orderInput(
      { ...values(), lines: [{ ...line, price: '9', vat: '1000' }] },
      { amend: false },
    ).input;
    expect(edited?.lines[0]).toMatchObject({ unit_price_cents: 900, vat_rate_bp: 1000 });
  });

  it('applies promotions by ID or by code, with their lines', () => {
    const { input } = orderInput(
      {
        ...values(),
        promotions: [
          { promotion_id: 'PR1', name: 'x', code: '', lines: [0] },
          { promotion_id: '', name: 'y', code: ' PROMO ', lines: [] },
        ],
      },
      { amend: false },
    );
    expect(input?.promotions).toEqual([{ promotion_id: 'PR1', lines: [0] }, { code: 'PROMO' }]);
  });

  it('validates the fields', () => {
    expect(orderInput({ ...values(), site_id: '', lines: [] }, { amend: false }).errors).toEqual({
      site_id: 'required',
      lines: 'required',
    });
    expect(orderInput(values(), { amend: true }).errors).toEqual({ reason: 'required' });
    expect(orderInput({ ...values(), reason: 'Ajout' }, { amend: true }).input?.reason).toBe(
      'Ajout',
    );
    const bad = { ...free(), quantity: '0', price: 'x', discount: '200', description: '' };
    expect(
      orderInput({ ...values(), lines: [bad], delivery_date: 'x' }, { amend: false }).errors,
    ).toEqual({
      delivery_date: 'date',
      'lines[0].quantity': 'quantity_range',
      'lines[0].unit_price_cents': 'amount',
      'lines[0].description': 'required',
      'lines[0].discount_bp': 'percent',
    });
    expect(
      orderInput({ ...values(), lines: [{ ...free(), price: '' }] }, { amend: false }).errors,
    ).toEqual({ 'lines[0].unit_price_cents': 'required' });
  });
});

describe('orderFieldErrors', () => {
  it('maps server codes to messages', () => {
    expect(
      orderFieldErrors({
        'lines[0].unit_price_cents': 'range',
        'lines[0].discount_bp': 'range',
        'lines[0].attributes.size': 'number',
        'lines[1].quantity': 'below_invoiced',
        reason: 'required',
      }),
    ).toEqual({
      'lines[0].unit_price_cents': 'amount',
      'lines[0].discount_bp': 'percent',
      'lines[0].attributes.size': 'attr_number',
      'lines[1].quantity': 'below_invoiced',
      reason: 'required',
    });
  });
});

describe('invoiceRequest', () => {
  const base = {
    mode: 'full' as const,
    deposit: '30',
    quantities: {},
    service_date: '',
    notes: '',
  };
  const left = { L1: 2, L2: 5 };

  it('builds a full invoice with optional date and notes', () => {
    expect(invoiceRequest(base, left).input).toEqual({ mode: 'full' });
    expect(
      invoiceRequest({ ...base, service_date: '2026-03-01', notes: ' Merci ' }, left).input,
    ).toEqual({ mode: 'full', service_date: '2026-03-01', notes: 'Merci' });
    expect(invoiceRequest({ ...base, service_date: 'x' }, left).errors).toEqual({
      service_date: 'date',
    });
  });

  it('builds a deposit invoice', () => {
    expect(invoiceRequest({ ...base, mode: 'deposit' }, left).input).toEqual({
      mode: 'deposit',
      deposit_bp: 3000,
    });
    expect(invoiceRequest({ ...base, mode: 'deposit', deposit: '0' }, left).errors).toEqual({
      deposit: 'percent',
    });
    expect(invoiceRequest({ ...base, mode: 'deposit', deposit: '101' }, left).errors).toEqual({
      deposit: 'percent',
    });
  });

  it('builds a delivery invoice from the quantities left', () => {
    expect(
      invoiceRequest({ ...base, mode: 'delivery', quantities: { L1: '2', L2: '' } }, left).input,
    ).toEqual({ mode: 'delivery', lines: [{ line_id: 'L1', quantity: 2 }] });
    expect(invoiceRequest({ ...base, mode: 'delivery', quantities: {} }, left).errors).toEqual({
      quantities: 'required',
    });
    expect(
      invoiceRequest({ ...base, mode: 'delivery', quantities: { L1: '3', L2: '1.5' } }, left)
        .errors,
    ).toEqual({ 'quantities.L1': 'quantity_range', 'quantities.L2': 'quantity_range' });
  });
});

describe('toggleIndex', () => {
  it('adds and removes an index', () => {
    expect(toggleIndex([0], 2, true)).toEqual([0, 2]);
    expect(toggleIndex([0, 2], 2, true)).toEqual([0, 2]);
    expect(toggleIndex([0, 2], 0, false)).toEqual([2]);
  });
});
