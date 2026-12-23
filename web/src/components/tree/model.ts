/** Tree data shared by the view and the pending moves. */

/** Node of a tree. Siblings are shown in the order of the list; parents may come after children. */
export interface TreeNode<T = unknown> {
  /** Unique in the whole tree. */
  id: string;
  /** `null` for a root; a node whose parent is not in the list is not shown. */
  parentId: string | null;
  /** Plain text name (accessible name, keyboard search, move dialog). */
  label: string;
  data: T;
  /** Can hold children, even when none is known yet (lazy loading, empty folder). */
  isBranch?: boolean;
  /**
   * Siblings of a lower group come first (0 by default); a node is only reordered among its own
   * group, e.g. folders (0) before files (1).
   */
  group?: number;
  /** False for a node that stays where it is. */
  canMove?: boolean;
}

/** Place in a tree: next to `anchor`, or last of its group without one. */
export interface TreeTarget {
  parentId: string | null;
  anchor?: { id: string; side: 'before' | 'after' };
}

/** Move asked by the user; the node is kept because it may not be loaded any more. */
export interface TreeMove<T = unknown> {
  node: TreeNode<T>;
  target: TreeTarget;
}

/** Node whose place differs from the saved one. */
export interface TreeChange<T = unknown> {
  node: TreeNode<T>;
  /** Saved parent. */
  from: string | null;
  /** New parent (the same one when the node was only reordered). */
  to: string | null;
}

export interface TreeIndex<T> {
  byId: ReadonlyMap<string, TreeNode<T>>;
  children: ReadonlyMap<string | null, readonly TreeNode<T>[]>;
}

const groupOf = (node: TreeNode) => node.group ?? 0;

/** Nodes by ID and by parent. */
export function indexTree<T>(nodes: readonly TreeNode<T>[]): TreeIndex<T> {
  const byId = new Map<string, TreeNode<T>>();
  const children = new Map<string | null, TreeNode<T>[]>();
  for (const node of nodes) {
    if (byId.has(node.id)) continue;
    byId.set(node.id, node);
    const siblings = children.get(node.parentId);
    if (siblings) siblings.push(node);
    else children.set(node.parentId, [node]);
  }
  for (const siblings of children.values()) siblings.sort((a, b) => groupOf(a) - groupOf(b));
  return { byId, children };
}

/** IDs from the root to the node, itself included. */
export function pathOf<T>(byId: TreeIndex<T>['byId'], id: string | null): string[] {
  const path: string[] = [];
  let current = id === null ? undefined : byId.get(id);
  while (current && !path.includes(current.id)) {
    path.unshift(current.id);
    current = current.parentId === null ? undefined : byId.get(current.parentId);
  }
  return path;
}

/** True when `id` is `ancestor` or one of its descendants. */
export const isWithin = <T>(byId: TreeIndex<T>['byId'], id: string | null, ancestor: string) =>
  pathOf(byId, id).includes(ancestor);

/** Levels under a node, itself included, among the nodes accepted by `counts`. */
export function heightOf<T>(
  children: TreeIndex<T>['children'],
  id: string,
  counts: (node: TreeNode<T>) => boolean = () => true,
): number {
  const below = (children.get(id) ?? []).filter(counts);
  return 1 + Math.max(0, ...below.map((n) => heightOf(children, n.id, counts)));
}

/** Applies the moves in order; the ones that no longer make sense are skipped. */
export function replayMoves<T>(
  nodes: readonly TreeNode<T>[],
  moves: readonly TreeMove<T>[],
): TreeNode<T>[] {
  if (moves.length === 0) return [...nodes];
  const index = indexTree(nodes);
  const byId = new Map(index.byId);
  const children = new Map([...index.children].map(([id, list]) => [id, list.map((n) => n.id)]));
  for (const { node, target } of moves) {
    const { parentId, anchor } = target;
    if (parentId !== null && (!byId.has(parentId) || isWithin(byId, parentId, node.id))) continue;
    const current = byId.get(node.id) ?? node;
    const old = children.get(current.parentId);
    if (old?.includes(node.id)) {
      children.set(
        current.parentId,
        old.filter((id) => id !== node.id),
      );
    }
    byId.set(node.id, { ...current, parentId });
    const siblings = [...(children.get(parentId) ?? [])];
    const at = anchor ? siblings.indexOf(anchor.id) : -1;
    if (anchor && at >= 0) siblings.splice(anchor.side === 'before' ? at : at + 1, 0, node.id);
    else {
      const next = siblings.findIndex((id) => groupOf(byId.get(id) ?? node) > groupOf(node));
      siblings.splice(next < 0 ? siblings.length : next, 0, node.id);
    }
    children.set(parentId, siblings);
  }
  return [...children.values()].flat().flatMap((id) => byId.get(id) ?? []);
}

/** Siblings of a node before it, among those that kept this parent. */
function before<T>(index: TreeIndex<T>, node: TreeNode<T>, other: TreeIndex<T>): Set<string> {
  const seen = new Set<string>();
  for (const sibling of index.children.get(node.parentId) ?? []) {
    if (sibling.id === node.id) break;
    if (other.byId.get(sibling.id)?.parentId === node.parentId) seen.add(sibling.id);
  }
  return seen;
}

/** Moved nodes whose final place differs from the saved one. */
export function changesOf<T>(
  nodes: readonly TreeNode<T>[],
  moves: readonly TreeMove<T>[],
): TreeChange<T>[] {
  if (moves.length === 0) return [];
  const base = indexTree(nodes);
  const next = indexTree(replayMoves(nodes, moves));
  const moved = new Map(moves.map((m) => [m.node.id, m.node]));
  // The first move knows the saved parent of a node that is not loaded.
  for (const m of [...moves].reverse()) moved.set(m.node.id, m.node);
  const changes: TreeChange<T>[] = [];
  for (const [id, stored] of moved) {
    const saved = base.byId.get(id) ?? stored;
    const node = next.byId.get(id);
    if (!node) continue;
    const change = { node, from: saved.parentId, to: node.parentId };
    if (saved.parentId !== node.parentId) changes.push(change);
    else if (base.byId.has(id)) {
      const was = before(base, saved, next);
      const is = before(next, node, base);
      if (was.size !== is.size || [...was].some((x) => !is.has(x))) changes.push(change);
    }
  }
  return changes;
}
