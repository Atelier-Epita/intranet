import { describe, expect, it } from 'vitest';
import {
  lineCounts,
  option,
  optionLine,
  production,
  productionLine,
  unit,
} from '../../../test/productionFixtures';
import {
  chunk,
  fileCount,
  itemTitle,
  optionProgress,
  parseTarget,
  splitPast,
  textsOf,
} from './items';
import { itemNodes, leftoverCount, lineNodes, optionLineNodes } from './nodes';
import { rightsOf } from './ProductionContext';

describe('items', () => {
  it('names an item and what to apply', () => {
    expect(itemTitle(unit())).toBe('Mug 1/20');
    expect(itemTitle(unit({ count: 1 }))).toBe('Mug');
    const item = unit({
      personalization: [
        { key: 'a', label: 'A', type: 'text', text: 'Bon\n café ' },
        { key: 'b', label: 'B', type: 'text', text: 'Merci' },
        {
          key: 'c',
          label: 'C',
          type: 'file',
          files: [{ id: 'F', name: 'a.stl', content_type: '' }],
        },
      ],
    });
    expect(textsOf(item)).toBe('Bon café / Merci');
    expect(fileCount(item)).toBe(1);
  });

  it('counts the live options at any depth', () => {
    const nested = option({ options: [option({ id: 'V2', status: 'done' })] });
    const failed = option({ id: 'V3', status: 'failed' });
    expect(optionProgress(unit({ options: [nested, failed] }))).toEqual({ total: 2, done: 1 });
  });

  it('sets aside what is cancelled or replaced, not a failure nothing replaces', () => {
    const items = [
      unit({ id: 'A', status: 'failed' }),
      unit({ id: 'B', replaces_id: 'A' }),
      unit({ id: 'C', status: 'failed' }),
      unit({ id: 'D', status: 'cancelled' }),
      unit({ id: 'E', status: 'failed', surplus: true }),
    ];
    const { current, past } = splitPast(items);
    expect(current.map((i) => i.id)).toEqual(['B', 'C']);
    expect(past.map((i) => i.id)).toEqual(['A', 'D', 'E']);
  });

  it('reads the target of a dialog and cuts lists', () => {
    expect(parseTarget('line:L1')).toEqual({ kind: 'line', id: 'L1' });
    expect(parseTarget('item:I1')).toEqual({ kind: 'item', id: 'I1' });
    expect(parseTarget('all')).toEqual({ kind: 'all' });
    expect(parseTarget('item:')).toEqual({ kind: 'selection' });
    expect(parseTarget(undefined)).toEqual({ kind: 'selection' });
    expect(chunk([1, 2, 3], 2)).toEqual([[1, 2], [3]]);
  });
});

describe('rightsOf', () => {
  it('lets nothing change once the order is closed, but labels can be printed', () => {
    expect(rightsOf(production())).toEqual({ update: true, task: true, fail: true, print: true });
    expect(rightsOf(production({ locked: true }))).toEqual({
      update: false,
      task: false,
      fail: false,
      print: true,
    });
    expect(rightsOf(undefined).task).toBe(false);
  });
});

describe('production tree', () => {
  it('nests the lines as sold and reads the options in their units', () => {
    const [mug, engraving, service] = lineNodes([
      productionLine(),
      optionLine(),
      productionLine({ line_id: 'L3', name: 'Livraison', producible: false, counts: lineCounts() }),
    ]);
    expect(mug).toMatchObject({ id: 'line:L1', parentId: null, isBranch: true });
    expect(engraving).toMatchObject({
      parentId: 'line:L1',
      data: { isOption: true, source: { filters: { line: 'L1' } } },
    });
    expect(service?.isBranch).toBe(false);
  });

  it('reads an option of something not produced at its own line', () => {
    const [, engraving] = lineNodes([
      productionLine({ producible: false, counts: lineCounts() }),
      optionLine(),
    ]);
    expect(engraving?.data).toMatchObject({ source: { filters: { line: 'L2' } } });
  });

  it('puts the options below their unit, the replaced ones last', () => {
    const rows = itemNodes(
      [unit({ id: 'U0', status: 'failed' }), unit({ replaces_id: 'U0', options: [option()] })],
      'line:L1',
    );
    expect(rows.map((r) => [r.id, r.parentId])).toEqual([
      ['line:L1/U1', 'line:L1'],
      ['line:L1/U1/V1', 'line:L1/U1'],
      ['line:L1/U0', 'line:L1'],
    ]);
    expect(rows[2]?.data).toMatchObject({ past: true });
  });

  it('lists the items of an option line with the unit they go on', () => {
    const rows = optionLineNodes([unit({ options: [option()] })], 'L2', 'line:L2');
    expect(rows).toHaveLength(1);
    expect(rows[0]?.data).toMatchObject({ item: { id: 'V1' }, host: { id: 'U1' } });
  });

  it('tells how many items the order no longer asks for', () => {
    expect(leftoverCount([productionLine(), optionLine()], 42)).toBe(2);
    expect(leftoverCount([productionLine()], 10)).toBe(0);
  });
});
