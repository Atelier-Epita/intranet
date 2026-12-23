import { describe, expect, it } from 'vitest';
import type { Category } from '../../api/salesTypes';
import { changesOf, indexTree, replayMoves, type TreeMove } from '../../components/tree/model';
import { category, product } from '../../test/salesFixtures';
import {
  arrangeBatches,
  arrangeInput,
  type CatalogueEntry,
  type CatalogueNode,
  canDropInCatalogue,
  catalogueNodes,
  UNCATEGORISED,
} from './catalogueNodes';
import { categoryPlaces, parentOptions } from './categoryTree';

const cat = (id: string, parent_id = '', position = 0): Category =>
  category({ id, name: id, parent_id, position });
/** Six levels under `a`, and `z` alone. */
const DEEP = ['a', 'b', 'c', 'd', 'e', 'f'].map((id, i, all) => cat(id, all[i - 1]));

const find = (nodes: CatalogueNode[], id: string) =>
  nodes.find((n) => n.id === id) as CatalogueNode;
function arrange(nodes: CatalogueNode[], ...moves: [string, TreeMove['target']][]) {
  const list: TreeMove<CatalogueEntry>[] = moves.map(([id, target]) => ({
    node: find(nodes, id),
    target,
  }));
  return arrangeInput(replayMoves(nodes, list), changesOf(nodes, list));
}

describe('categoryPlaces', () => {
  it('orders by position then name, orphans at the root', () => {
    const list = [cat('z', '', 1), cat('m'), cat('k', 'm'), cat('lost', 'gone')];
    expect(categoryPlaces(list).map((p) => `${p.depth} ${p.path}`)).toEqual([
      '1 lost',
      '1 m',
      '2 m › k',
      '1 z',
    ]);
  });

  it('offers the parents that make neither a cycle nor a seventh level', () => {
    const all = [...DEEP, cat('z')];
    const ids = (id?: string) => parentOptions(all, id).map((o) => o.id);
    expect(ids()).toEqual(['a', 'b', 'c', 'd', 'e', 'z']);
    expect(ids('e')).toEqual(['a', 'b', 'c', 'd', 'z']);
    expect(ids('b')).toEqual(['a', 'z']);
  });
});

describe('canDropInCatalogue', () => {
  const nodes = catalogueNodes(
    [...DEEP, cat('z')],
    new Map([['a', [product({ id: 'p' })]]]),
    'None',
  );
  const can = (id: string, parent: string | null) =>
    canDropInCatalogue(
      find(nodes, id),
      parent === null ? null : find(nodes, parent),
      indexTree(nodes),
    );

  it('keeps products in a node and categories in categories', () => {
    expect(can('p', null)).toBe(false);
    expect(can('p', UNCATEGORISED)).toBe(true);
    expect(can('p', 'f')).toBe(true);
    expect(can('z', UNCATEGORISED)).toBe(false);
    expect(can('b', null)).toBe(true);
  });

  it('limits the depth, subcategories included', () => {
    expect(can('z', 'e')).toBe(true);
    expect(can('z', 'f')).toBe(false);
    expect(can('b', 'z')).toBe(true);
    expect(can('a', 'z')).toBe(false);
  });
});

describe('arrangeInput', () => {
  const p = (id: string, position = 0) => product({ id, position, version: 7 });

  it('renumbers the siblings that have to follow only', () => {
    const nodes = catalogueNodes([cat('a')], new Map([['a', [p('p1'), p('p2'), p('p3', 9)]]]), '');
    expect(arrange(nodes, ['p2', { parentId: 'a', anchor: { id: 'p1', side: 'before' } }])).toEqual(
      {
        categories: [],
        products: [
          { id: 'p2', version: 7, category_id: 'a', position: 0 },
          { id: 'p1', version: 7, category_id: 'a', position: 1 },
        ],
      },
    );
  });

  it('appends after the last position, and empties the category of the uncategorised', () => {
    const nodes = catalogueNodes(
      [cat('a'), cat('b')],
      new Map([
        ['a', [p('p1')]],
        ['b', [p('p2', 4)]],
      ]),
      '',
    );
    expect(arrange(nodes, ['p1', { parentId: 'b' }]).products).toEqual([
      { id: 'p1', version: 7, category_id: 'b', position: 5 },
    ]);
    expect(arrange(nodes, ['p1', { parentId: UNCATEGORISED }]).products).toEqual([
      { id: 'p1', version: 7, category_id: '', position: 0 },
    ]);
    expect(arrange(nodes, ['b', { parentId: 'a' }]).categories).toEqual([
      { id: 'b', version: 1, parent_id: 'a', position: 0 },
    ]);
  });
});

describe('arrangeBatches', () => {
  const list = Array.from({ length: 12 }, (_, i) =>
    product({ id: `p${String(i).padStart(2, '0')}`, position: 0 }),
  );
  const nodes = catalogueNodes([cat('a')], new Map([['a', list]]), '');
  const target = { parentId: 'a', anchor: { id: 'p00', side: 'before' as const } };
  const input = arrange(nodes, ['p11', target]);

  it('keeps one request within the limit', () => {
    expect(arrangeBatches(input, new Set(['p11']), 12)).toEqual([input]);
  });

  it('keeps the order until the last request, which holds the move', () => {
    const batches = arrangeBatches(input, new Set(['p11']), 5) ?? [];
    expect(batches.map((b) => b.products.length)).toEqual([5, 5, 2]);
    const at = new Map(list.map((p) => [p.id, p.position ?? 0]));
    const order = () =>
      [...at].sort((a, b) => a[1] - b[1] || (a[0] < b[0] ? -1 : 1)).map(([id]) => id);
    const others = order().filter((id) => id !== 'p11');
    for (const [i, batch] of batches.entries()) {
      expect(batch.products.some((p) => p.id === 'p11')).toBe(i === batches.length - 1);
      for (const p of batch.products) at.set(p.id, p.position);
      expect(order().filter((id) => id !== 'p11')).toEqual(others);
    }
    expect(order()).toEqual(['p11', ...others]);
  });

  it('refuses more asked moves than a request holds', () => {
    expect(arrangeBatches(input, new Set(input.products.map((p) => p.id)), 5)).toBeUndefined();
  });
});
