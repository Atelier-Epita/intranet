import { describe, expect, it } from 'vitest';
import type { Attribute, Product } from '../../api/salesTypes';
import { product as base, variant } from '../../test/salesFixtures';
import { checkAttribute } from './attributeValues';
import {
  defaultValues,
  productInput,
  productValues,
  reprefill,
  salesFieldErrors,
  webUrl,
} from './productForm';
import type { VariantValues } from './variantForm';

const schema: Attribute[] = [
  { key: 'size', label: 'Taille', type: 'enum', required: true, options: ['S', 'M', 'L'] },
  { key: 'weight', label: 'Poids', type: 'number', required: false },
  { key: 'washable', label: 'Lavable', type: 'bool', required: false },
  { key: 'since', label: 'Depuis', type: 'date', required: false },
  { key: 'note', label: 'Note', type: 'text', required: false },
];

const product = (o: Partial<Product> = {}) =>
  base({
    attributes: { weight: '0.2' },
    variants: [variant({ pricing: { mode: 'fixed', value: 1100 } })],
    tasks: [{ name: 'Presser', mode: 'per_unit' }],
    ...o,
  });
const row = (o: Partial<VariantValues>): VariantValues => ({
  sku: 'X',
  values: {},
  cost: '',
  rule: { mode: 'inherit', value: '' },
  inventory_item_id: '',
  active: true,
  ...o,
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
    expect(v.variants[0]?.rule).toEqual({ mode: 'fixed', value: '11,00' });
    const { input, errors } = productInput(v, schema);
    expect(errors).toEqual({});
    expect(input).toMatchObject({
      sku: 'TS-01',
      price_cents: 1250,
      vat_rate_bp: 2000,
      cost_cents: null,
      attributes: { weight: '0.2' },
      variant_axes: ['size'],
      pricing: { mode: 'fixed', value: 0 },
      variants: [
        { sku: 'TS-01-S', values: { size: 'S' }, pricing: { mode: 'fixed', value: 1100 } },
      ],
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
    v.variants.push(row({ sku: 'TS-01-S', cost: 'x', rule: { mode: 'fixed', value: '' } }));
    // A value of its own is offered on the article.
    v.variants.push(row({ sku: '', values: { size: 'XL' } }));
    const { errors } = productInput(v, schema);
    expect(errors).toMatchObject({
      'variants[1].sku': 'duplicate',
      'variants[1].values.size': 'required',
      'variants[1].cost_cents': 'amount',
      'variants[1].pricing.value': 'required',
      'variants[2].sku': 'required',
    });
    expect(errors).not.toHaveProperty('variants[2].values.size');
    const own = productValues(product());
    own.options = { size: ['S', 'XL'] };
    expect(productInput(own, schema).input?.attribute_options).toEqual({ size: ['S', 'XL'] });
    const noAxes = productInput({ ...productValues(product()), variant_axes: [] }, schema);
    expect(noAxes.input?.variants).toEqual([]);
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
    // The new category does not have the axis any more.
    expect(productInput(productValues(product()), []).input?.variant_axes).toEqual([]);
  });
});

describe('prices of a product', () => {
  const values = (o: Partial<ReturnType<typeof productValues>>) => ({
    ...productValues(product({ variants: [], variant_axes: [] })),
    ...o,
  });

  it('sends the rule with its value and needs a cost', () => {
    const rule = { mode: 'percent', value: '150' } as const;
    expect(productInput(values({ rule }), schema).errors).toEqual({ cost_cents: 'cost_required' });
    expect(
      productInput(values({ rule, cost: '9,78', cost_vat: '2000', price: '' }), schema).input,
    ).toMatchObject({
      pricing: { mode: 'percent', value: 15000 },
      cost_cents: 978,
      cost_vat_rate_bp: 2000,
    });
    const bad = productInput(values({ rule: { mode: 'amount', value: '-1' }, cost: '1' }), schema);
    expect(bad.errors).toEqual({ 'pricing.value': 'amount' });
  });

  it('only accepts web addresses for the retailer', () => {
    expect(webUrl(' https://shop.example/a ')).toBe('https://shop.example/a');
    expect(webUrl('javascript:alert(1)')).toBeUndefined();
    expect(webUrl('shop.example')).toBeUndefined();
    expect(productInput(values({ supplier_url: 'shop' }), schema).errors).toEqual({
      supplier_url: 'web_url',
    });
  });

  it('starts from the settings of the category until they are changed', () => {
    const axis = { ...(schema[0] as Attribute), variant: true };
    const next = defaultValues(
      { pricing: { mode: 'percent', value: 5000 }, cost_vat_rate_bp: 2000 },
      [axis, ...schema.slice(1)],
    );
    expect(next).toMatchObject({
      rule: { mode: 'inherit' },
      cost_vat: '2000',
      variant_axes: ['size'],
    });
    const v = { ...productValues(), cost_vat: '1000' };
    expect(reprefill(v, defaultValues(), next)).toMatchObject({ variant_axes: ['size'] });
    expect(reprefill(v, defaultValues(), next)).not.toHaveProperty('cost_vat');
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
        supplier_url: 'url',
        'variants[0].pricing.value': 'range',
      }),
    ).toEqual({
      sku: 'sku_format',
      'variants[0].sku': 'sku_format',
      'attributes.since': 'attr_date',
      'variants[1].values.weight': 'attr_number',
      'components[0].quantity': 'quantity_range',
      price_cents: 'amount',
      supplier_id: 'format',
      supplier_url: 'web_url',
      'variants[0].pricing.value': 'markup',
    });
  });
});
