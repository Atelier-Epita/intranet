import { describe, expect, it } from 'vitest';
import { changesOf, replayMoves, type TreeMove, type TreeNode } from './model';

const node = (id: string, parentId: string | null = null, group = 0): TreeNode => ({
  id,
  parentId,
  label: id,
  data: null,
  isBranch: group === 0,
  group,
});
const NODES = [node('a'), node('b'), node('c'), node('a1', 'a', 1), node('a2', 'a', 1)];
const move = (id: string, target: TreeMove['target'], from = NODES): TreeMove => ({
  node: from.find((n) => n.id === id) ?? node(id),
  target,
});
const childrenOf = (nodes: TreeNode[], parent: string | null) =>
  nodes.filter((n) => n.parentId === parent).map((n) => n.id);

describe('replayMoves', () => {
  it('moves next to a sibling or last of its group', () => {
    const moves = [
      move('c', { parentId: null, anchor: { id: 'a', side: 'before' } }),
      move('b', { parentId: 'a' }),
      move('a1', { parentId: 'a', anchor: { id: 'a2', side: 'after' } }),
    ];
    const next = replayMoves(NODES, moves);
    expect(childrenOf(next, null)).toEqual(['c', 'a']);
    expect(childrenOf(next, 'a')).toEqual(['b', 'a2', 'a1']);
  });

  it('skips cycles and unknown parents, and appends when the anchor is gone', () => {
    const next = replayMoves(NODES, [
      move('b', { parentId: 'a' }),
      move('a', { parentId: 'b' }),
      move('c', { parentId: 'nowhere' }),
      move('a1', { parentId: 'b', anchor: { id: 'gone', side: 'before' } }),
    ]);
    expect(childrenOf(next, null)).toEqual(['a', 'c']);
    expect(childrenOf(next, 'b')).toEqual(['a1']);
  });

  it('keeps the move of a node that is not loaded, with fresh data once it is', () => {
    const far = { ...node('x', 'c', 1), data: 'old' };
    const moves: TreeMove[] = [{ node: far, target: { parentId: 'a' } }];
    expect(childrenOf(replayMoves(NODES, moves), 'a')).toEqual(['a1', 'a2', 'x']);
    const next = replayMoves([...NODES, { ...far, data: 'new' }], moves);
    expect(childrenOf(next, 'c')).toEqual([]);
    expect(next.find((n) => n.id === 'x')?.data).toBe('new');
  });
});

describe('changesOf', () => {
  it('counts the moved nodes only, and none once they are back', () => {
    const there = move('a', { parentId: null, anchor: { id: 'c', side: 'after' } });
    expect(changesOf(NODES, [there])).toMatchObject([{ node: { id: 'a' }, from: null, to: null }]);
    const back = move('a', { parentId: null, anchor: { id: 'b', side: 'before' } });
    expect(changesOf(NODES, [there, back])).toEqual([]);
  });

  it('keeps the first parent of a node that is not loaded', () => {
    const far = node('x', 'c', 1);
    expect(
      changesOf(NODES, [
        { node: far, target: { parentId: 'a' } },
        { node: { ...far, parentId: 'a' }, target: { parentId: 'b' } },
      ]),
    ).toMatchObject([{ from: 'c', to: 'b' }]);
  });
});
