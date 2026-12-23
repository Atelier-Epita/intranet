import { describe, expect, it } from 'vitest';
import type { Attribute, Product } from '../../api/salesTypes';
import {
  checkAttribute,
  deltaToInput,
  parseDelta,
  productInput,
  productValues,
  salesFieldErrors,
} from './productForm';

const schema: Attribute[] = [
  { key: 'size', label: 'Taille', type: 'enum', required: true, options: ['S', 'M', 'L'] },
  { key: 'weight', label: 'Poids', type: 'number', required: false },
  { key: 'washable', label: 'Lavable', type: 'bool', required: false },
  { key: 'since', label: 'Depuis', type: 'date', required: false },
  { key: 'note', label: 'Note', type: 'text', required: false },
];

function product(o: Partial<Product> = {}): Product {
  return {
    id: 'P1',
    version: 1,
    position: 0,
    sku: 'TS-01',
    name: 'T-shirt',
    description: '',
    kind: 'good',
    unit: 'pièce',
    price_cents: 1250,
    vat_rate_bp: 2000,
    active: true,
    category_id: 'C1',
    supplier_id: '',
    supplier_ref: '',
    inventory_item_id: '',
    attributes: { weight: '0.2' },
    variant_axes: ['size'],
    variants: [{ sku: 'TS-01-S', values: { size: 'S' }, price_delta_cents: -150, active: true }],
    components: [],
    tasks: [{ name: 'Presser', mode: 'per_unit' }],
    option_groups: [],
    fields: [],
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

describe('price deltas', () => {
  it('formats and parses signed amounts', () => {
    expect(deltaToInput(-150)).toBe('-1,50');
    expect(deltaToInput(200, 'en')).toBe('2.00');
    expect(deltaToInput(0)).toBe('');
    expect(parseDelta('')).toBe(0);
    expect(parseDelta('-1,50')).toBe(-150);
    expect(parseDelta('+2')).toBe(200);
    expect(parseDelta('abc')).toBeUndefined();
  });
});

describe('checkAttribute', () => {
  it('validates each type', () => {
    expect(checkAttribute(schema[0] as Attribute, 'M')).toBeUndefined();
    expect(checkAttribute(schema[0] as Attribute, 'XL')).toBe('oneof');
    expect(checkAttribute(schema[1] as Attribute, '12,5')).toBeUndefined();
    expect(checkAttribute(schema[1] as Attribute, 'douze')).toBe('attr_number');
    expect(checkAttribute(schema[2] as Attribute, 'maybe')).toBe('attr_bool');
    expect(checkAttribute(schema[3] as Attribute, '2026-02-30x')).toBe('attr_date');
    expect(checkAttribute(schema[3] as Attribute, '2026-02-03')).toBeUndefined();
    expect(checkAttribute(schema[4] as Attribute, 'x'.repeat(201))).toBe('max');
    expect(checkAttribute(schema[4] as Attribute, '')).toBeUndefined();
  });
});

describe('productInput', () => {
  it('round-trips a product with variants and tasks', () => {
    const v = productValues(product());
    expect(v.price).toBe('12,50');
    expect(v.variants[0]?.delta).toBe('-1,50');
    const { input, errors } = productInput(v, schema);
    expect(errors).toEqual({});
    expect(input).toMatchObject({
      sku: 'TS-01',
      price_cents: 1250,
      vat_rate_bp: 2000,
      cost_cents: null,
      attributes: { weight: '0.2' },
      variant_axes: ['size'],
      variants: [{ sku: 'TS-01-S', values: { size: 'S' }, price_delta_cents: -150 }],
      tasks: [{ name: 'Presser', mode: 'per_unit' }],
    });
  });

  it('reports client-side errors', () => {
    const v = productValues();
    v.sku = 'bad sku';
    v.price = 'abc';
    v.cost = 'x';
    v.supplier_ref = 'REF';
    v.inventory_item_id = 'nope';
    v.category_id = 'C1';
    v.attributes = { weight: 'heavy' };
    v.tasks = [
      { name: 'A', mode: 'per_order', description: '' },
      { name: 'a', mode: 'per_order', description: '' },
      { name: '', mode: 'per_order', description: '' },
    ];
    v.components = [{ product_id: '', variant_sku: '', quantity: '0' }];
    const { input, errors } = productInput(v, schema);
    expect(input).toBeUndefined();
    expect(errors).toMatchObject({
      sku: 'sku_format',
      name: 'required',
      price_cents: 'amount',
      cost_cents: 'amount',
      supplier_ref: 'requires_supplier',
      inventory_item_id: 'format',
      'attributes.weight': 'attr_number',
      'tasks[1].name': 'duplicate',
      'tasks[2].name': 'required',
      'components[0].product_id': 'required',
      'components[0].quantity': 'quantity_range',
    });
  });

  it('checks variants against the axes', () => {
    const v = productValues(product());
    v.variants.push({
      sku: 'TS-01-S',
      values: {},
      delta: 'x',
      inventory_item_id: '',
      active: true,
    });
    v.variants.push({
      sku: '',
      values: { size: 'XL' },
      delta: '',
      inventory_item_id: '',
      active: true,
    });
    const { errors } = productInput(v, schema);
    expect(errors).toMatchObject({
      'variants[1].sku': 'duplicate',
      'variants[1].values.size': 'required',
      'variants[1].price_delta_cents': 'amount',
      'variants[2].sku': 'required',
      'variants[2].values.size': 'oneof',
    });
    const noAxes = productInput({ ...productValues(product()), variant_axes: [] }, schema);
    expect(noAxes.errors.variants).toBe('requires_axes');
    const bundle = productValues(product());
    bundle.components = [{ product_id: 'P2', variant_sku: '', quantity: '1' }];
    expect(productInput(bundle, schema).errors.components).toBe('bundle_with_variants');
  });

  it('drops attributes outside the schema and converts decimal commas', () => {
    const v = productValues(product({ variant_axes: [], variants: [] }));
    v.attributes = { weight: '1,5', ghost: 'x', note: '  ' };
    v.components = [{ product_id: 'P2', variant_sku: 'mug-b', quantity: '2' }];
    v.cost = '3';
    const { input } = productInput(v, schema);
    expect(input?.attributes).toEqual({ weight: '1.5' });
    expect(input?.components).toEqual([{ product_id: 'P2', variant_sku: 'MUG-B', quantity: 2 }]);
    expect(input?.cost_cents).toBe(300);
    expect(productInput(productValues(product()), []).errors.variants).toBe('requires_axes');
  });
});

describe('salesFieldErrors', () => {
  it('maps ambiguous server codes', () => {
    expect(
      salesFieldErrors({
        sku: 'format',
        'variants[0].sku': 'format',
        'attributes.since': 'date',
        'variants[1].values.weight': 'number',
        'components[0].quantity': 'range',
        price_cents: 'range',
        supplier_id: 'format',
      }),
    ).toEqual({
      sku: 'sku_format',
      'variants[0].sku': 'sku_format',
      'attributes.since': 'attr_date',
      'variants[1].values.weight': 'attr_number',
      'components[0].quantity': 'quantity_range',
      price_cents: 'amount',
      supplier_id: 'format',
    });
  });
});
