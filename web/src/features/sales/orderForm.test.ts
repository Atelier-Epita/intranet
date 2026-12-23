import { describe, expect, it } from 'vitest';
import { order, orderLine, product } from '../../test/salesFixtures';
import { orderFieldErrors, orderInput, orderValues } from './orderForm';
import {
  catalogPrice,
  lineAmounts,
  lineFromProduct,
  linesFromOrder,
  lineTotal,
  newLine,
  sourcingOf,
  withVariant,
} from './orderLines';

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
    // Left to the server, which applies the same rule.
    expect(lineFromProduct(T, newLine()).sourcing).toBe('');
    expect(sourcingOf({ sourcing: '', kind: 'good' }, undefined)).toBe('resold');
    expect(sourcingOf({ sourcing: '', kind: 'service' }, undefined)).toBe('service_only');
    expect(sourcingOf({ sourcing: '', kind: 'good' }, 'customer_supplied')).toBe(
      'customer_supplied',
    );
    expect(sourcingOf({ sourcing: 'resold', kind: 'good' }, 'customer_supplied')).toBe('resold');
  });

  it('fills a line from a product and follows the variant price until edited', () => {
    const line = lineFromProduct(T, newLine(), 'fr');
    expect(line).toMatchObject({
      product_id: 'P1',
      variant_sku: 'TS-01-S',
      description: 'T-shirt brodé',
      price: '12,50',
      vat: '2000',
      sourcing: '',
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
  it('leaves the bundle components out and maps the promotion lines', () => {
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
    expect(v.promotions).toEqual([
      { promotion_id: 'PR1', name: 'Rentrée', code: '', lines: [v.lines[1]?.key] },
    ]);
  });
});

describe('lines with options', () => {
  const saved = [
    orderLine({ id: 'L1', quantity: 10, file_ids: ['F9'] }),
    orderLine({
      id: 'L2',
      parent_line_id: 'L1',
      kind: 'option',
      per_parent: 2,
      quantity: 20,
      product_id: 'P2',
      unit_price_cents: 300,
      invoiced_quantity: 1,
      personalization: [
        { key: 'text', label: 'Texte', type: 'text', text: 'Judo' },
        {
          key: 'design',
          label: 'Visuel',
          type: 'image',
          files: [{ id: 'F1', name: 'logo.png', content_type: 'image/png' }],
        },
      ],
    }),
    orderLine({ id: 'L3', parent_line_id: 'L1', kind: 'component' }),
  ];

  it('goes through the form without losing anything', () => {
    const lines = linesFromOrder(saved);
    expect(lines).toHaveLength(2);
    expect(lines[1]).toMatchObject({ parent: lines[0]?.key, quantity: '2', invoiced: true });
    const { input } = orderInput({ ...orderValues(), site_id: 'paris', lines }, { amend: false });
    expect(input?.lines).toHaveLength(1);
    expect(input?.lines[0]).toMatchObject({
      id: 'L1',
      quantity: 10,
      file_ids: ['F9'],
      options: [
        {
          id: 'L2',
          quantity: 2,
          personalization: [
            { key: 'text', text: 'Judo' },
            { key: 'design', file_ids: ['F1'] },
          ],
        },
      ],
    });
  });

  it('multiplies the options by their line and adds them up', () => {
    const lines = linesFromOrder(saved);
    const [root = '', option = ''] = lines.map((l) => l.key);
    const amounts = lineAmounts(lines, () => false);
    expect(amounts.get(option)).toEqual({ quantity: 20, net: 6000, total: 6000 });
    expect(amounts.get(root)).toEqual({ quantity: 10, net: 12500, total: 18500 });
    const free = lineAmounts(lines, (l) => l.key === root);
    expect(free.get(root)).toEqual({ quantity: 10, net: 0, total: 6000 });
    const invalid = lines.map((l) => (l.key === root ? { ...l, quantity: 'x' } : l));
    expect(lineAmounts(invalid, () => false).size).toBe(0);
  });

  it('reports the errors of an option under the key of the server', () => {
    const lines = linesFromOrder(saved).map((l) => (l.parent ? { ...l, quantity: '0' } : l));
    expect(
      orderInput({ ...orderValues(), site_id: 'paris', lines }, { amend: false }).errors,
    ).toEqual({ 'lines[0].options[0].quantity': 'quantity_range' });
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
    ...orderValues(),
    site_id: 'paris',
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

  it('applies promotions by ID or by code, to lines and options', () => {
    const root = free();
    const options = [
      { ...free(), parent: root.key },
      { ...free(), parent: root.key },
    ];
    const { input } = orderInput(
      {
        ...values(),
        lines: [root, ...options],
        promotions: [
          {
            promotion_id: 'PR1',
            name: 'x',
            code: '',
            lines: [root.key, options[1]?.key ?? '', 'removed'],
          },
          { promotion_id: '', name: 'y', code: ' PROMO ', lines: [] },
        ],
      },
      { amend: false },
    );
    expect(input?.promotions).toEqual([
      { promotion_id: 'PR1', lines: [0], option_lines: ['0.1'] },
      { code: 'PROMO' },
    ]);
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
        'lines[0].options': 'max',
        'lines[0].options[0].options': 'required',
        reason: 'required',
      }),
    ).toEqual({
      'lines[0].unit_price_cents': 'amount',
      'lines[0].discount_bp': 'percent',
      'lines[0].attributes.size': 'attr_number',
      'lines[1].quantity': 'below_invoiced',
      'lines[0].options': 'options_max',
      'lines[0].options[0].options': 'options_required',
      reason: 'required',
    });
  });
});
