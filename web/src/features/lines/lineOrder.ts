import {
  indexTree,
  isWithin,
  replayMoves,
  type TreeNode,
  type TreeTarget,
} from '../../components/tree/model';
import type { TreeMoves } from '../../components/tree/useTreeMoves';

/** Line of a form: the list is flat, `parent` is the key of the line it is an option of. */
export interface TreeLine {
  key: string;
  parent?: string;
}

export interface LinePlace<L> {
  line: L;
  /** Rank among its siblings, from the root ([0, 1]: second option of the first line). */
  path: readonly number[];
  /** Shown to the user: "1.2". */
  number: string;
}

/** Lines depth first, each followed by its options; a line whose parent is missing is a root. */
export function placesOf<L extends TreeLine>(lines: readonly L[]): LinePlace<L>[] {
  const keys = new Set(lines.map((l) => l.key));
  const children = new Map<string | undefined, L[]>();
  for (const line of lines) {
    const parent = line.parent && keys.has(line.parent) ? line.parent : undefined;
    const siblings = children.get(parent);
    if (siblings) siblings.push(line);
    else children.set(parent, [line]);
  }
  const out: LinePlace<L>[] = [];
  const visit = (parent: string | undefined, above: readonly number[]) => {
    (children.get(parent) ?? []).forEach((line, i) => {
      const path = [...above, i];
      out.push({ line, path, number: path.map((n) => n + 1).join('.') });
      visit(line.key, path);
    });
  };
  visit(undefined, []);
  return out;
}

/** Same lines, each followed by its options. */
export const depthFirst = <L extends TreeLine>(lines: readonly L[]): L[] =>
  placesOf(lines).map((p) => p.line);

export const optionsOf = <L extends TreeLine>(lines: readonly L[], key: string): L[] =>
  lines.filter((l) => l.parent === key);

/** Keys of a line and of everything below it. */
export function subtreeOf<L extends TreeLine>(lines: readonly L[], key: string): Set<string> {
  const inside = new Set([key]);
  for (const line of depthFirst(lines)) {
    if (line.parent && inside.has(line.parent)) inside.add(line.key);
  }
  return inside;
}

/** Key of the root line above a line (itself for a root). */
export function rootOf<L extends TreeLine>(lines: readonly L[], key: string): string {
  const parents = new Map(lines.map((l) => [l.key, l.parent]));
  let current = key;
  for (let up = parents.get(current); up && parents.has(up); up = parents.get(current))
    current = up;
  return current;
}

/** Removes a line with its options; `keepOptions` gives them to the parent of the line instead. */
export function withoutLine<L extends TreeLine>(
  lines: readonly L[],
  key: string,
  { keepOptions = false } = {},
): L[] {
  if (!keepOptions) {
    const gone = subtreeOf(lines, key);
    return lines.filter((l) => !gone.has(l.key));
  }
  const parent = lines.find((l) => l.key === key)?.parent;
  return lines.filter((l) => l.key !== key).map((l) => (l.parent === key ? { ...l, parent } : l));
}

export interface FormMovesOptions<L> {
  lines: readonly L[];
  labelOf: (line: L) => string;
  /** Whether a line may become an option of `parent` (`undefined`: a root line). */
  canDrop: (line: L, parent: L | undefined) => boolean;
  onChange: (lines: L[]) => void;
}

/**
 * Moves of a tree that belongs to a form: they change the values at once, and the save button of
 * the form keeps them (`useTreeMoves` has its own save bar).
 */
export function formMoves<L extends TreeLine>(options: FormMovesOptions<L>): TreeMoves<L> {
  const { labelOf, canDrop, onChange } = options;
  const nodes = depthFirst(options.lines).map(
    (line): TreeNode<L> => ({
      id: line.key,
      parentId: line.parent ?? null,
      label: labelOf(line),
      data: line,
    }),
  );
  const { byId } = indexTree(nodes);

  function canDropAt(node: TreeNode<L>, { parentId, anchor }: TreeTarget): boolean {
    const parent = parentId === null ? undefined : byId.get(parentId);
    if (parentId !== null && (!parent || isWithin(byId, parentId, node.id))) return false;
    if (anchor && (anchor.id === node.id || byId.get(anchor.id)?.parentId !== parentId)) {
      return false;
    }
    return canDrop(node.data, parent?.data);
  }

  return {
    nodes,
    changes: [],
    isMoved: () => false,
    parentOf: (id, fallback) => byId.get(id)?.parentId ?? fallback,
    canDropAt,
    move: (node, target) => {
      if (!canDropAt(node, target)) return;
      const moved = replayMoves(nodes, [{ node, target }]);
      onChange(depthFirst(moved.map((n) => ({ ...n.data, parent: n.parentId ?? undefined }))));
    },
    save: () => {},
    cancel: () => {},
    isSaving: false,
    error: undefined,
  };
}
