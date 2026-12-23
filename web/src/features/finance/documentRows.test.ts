import { describe, expect, it } from 'vitest';
import type { Line } from '../../api/financeTypes';
import { line } from '../../test/financeFixtures';
import { product } from '../../test/salesFixtures';
import {
  documentLines,
  followParents,
  optionRow,
  rowFromProduct,
  withQuantity,
} from './documentRows';
import { emptyRow, type LineRow, rowsFromLines } from './lineRows';

const PARENT = '01HZZZZZZZZZZZZZZZZZZZZZZ1';
const saved: Line[] = [
  { ...line, id: PARENT, product_id: 'P1', order_line_id: 'OL1', quantity: 10_000 },
  {
    ...line,
    id: '01HZZZZZZZZZZZZZZZZZZZZZZ2',
    parent_id: PARENT,
    quantity: 20_000,
    personalization: [
      { key: 'text', label: 'Texte', type: 'text', text: 'Judo' },
      {
        key: 'design',
        label: 'Visuel',
        type: 'image',
        files: [{ id: 'F1', name: 'logo.png', content_type: 'image/png' }],
      },
    ],
  },
  { ...line, kind: 'adjustment', quantity: -1000, description: 'Acompte' },
];
const quantities = (rows: readonly LineRow[]) => rows.map((r) => r.quantity);

describe('documentLines', () => {
  it('keeps the links, IDs and personalisation of saved lines', () => {
    const { lines, errors } = documentLines(rowsFromLines(saved));
    expect(errors).toEqual({});
    for (const [i, sent] of lines.entries()) {
      const { net_cents: _, vat_cents: __, ...expected } = saved[i] ?? line;
      expect(sent).toMatchObject(expected);
    }
    expect(lines[2]).not.toHaveProperty('id');
  });

  it('names a new line only when it has options, which follow it', () => {
    const parent: LineRow = { ...emptyRow(), description: 'Pull', unitPrice: '10' };
    const plain: LineRow = { ...emptyRow(), description: 'Port', unitPrice: '5' };
    const option = optionRow(emptyRow(), parent, { id: 'x', product: product(), variant: '' });
    const { lines } = documentLines([parent, plain, option]);
    expect(lines.map((l) => l.description)).toEqual(['Pull', 'T-shirt brodé', 'Port']);
    expect(lines[0]?.id).toMatch(/^[0-9A-Z]{26}$/);
    expect(lines[1]).toMatchObject({ parent_id: lines[0]?.id, product_id: 'P1' });
    expect(lines[2]).not.toHaveProperty('id');
  });
});

describe('withQuantity', () => {
  it('scales the options with their line, through an empty field', () => {
    const rows = rowsFromLines(saved);
    const key = rows[0]?.key ?? '';
    const emptied = withQuantity(rows, key, '');
    expect(quantities(emptied)).toEqual(['', '20', '1']);
    expect(quantities(withQuantity(emptied, key, '30'))).toEqual(['30', '60', '1']);
  });

  it('remembers the ratio of an option edited by hand', () => {
    const rows = rowsFromLines(saved);
    const [parent = '', option = ''] = rows.map((r) => r.key);
    const edited = withQuantity(rows, option, '5');
    expect(quantities(withQuantity(edited, parent, '20'))).toEqual(['20', '10', '1']);
  });
});

describe('followParents', () => {
  const row = (key: string, quantity: string, parent?: string, ratio?: number): LineRow => ({
    ...emptyRow(),
    key,
    quantity,
    parent,
    ratio,
  });
  const rows = [
    row('A', '10'),
    row('opt', '10', 'A', 1),
    row('sub', '30', 'opt', 3),
    row('B', '2'),
    row('other', '5', 'B', 2.5),
  ];
  const move = (key: string, parent?: string) =>
    followParents(
      rows,
      rows.map((r) => (r.key === key ? { ...r, parent } : r)),
    );

  it('gives an option and its own options the quantity of the new parent', () => {
    expect(quantities(move('opt', 'B'))).toEqual(['10', '2', '6', '2', '5']);
  });

  it('forgets the ratio of a line that becomes a root', () => {
    expect(move('opt')[1]).toMatchObject({ quantity: '10', ratio: undefined });
  });

  it('changes nothing for a reorder', () => {
    expect(followParents(rows, rows)).toEqual(rows);
  });
});

it('fills a line from an article', () => {
  const variants = [
    {
      sku: 'S',
      values: { size: 'S', finish: 'Mat' } as Record<string, string>,
      price_delta_cents: 0,
      active: true,
    },
    { sku: 'M', values: { size: 'M' }, price_delta_cents: 150, active: true },
  ];
  expect(rowFromProduct(product({ variants }), 'M')).toMatchObject({
    description: 'T-shirt brodé — M',
    unitPrice: '14,00',
  });
  expect(rowFromProduct(product({ variants }), 'S').description).toBe('T-shirt brodé — S / Mat');
  expect(rowFromProduct(product(), '')).toMatchObject({
    productId: 'P1',
    description: 'T-shirt brodé',
    unit: 'pièce',
    unitPrice: '12,50',
    vatRate: 2000,
  });
});
