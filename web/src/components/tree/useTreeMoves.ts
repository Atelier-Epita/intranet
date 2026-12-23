import { useMutation } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from '../toast';
import {
  changesOf,
  indexTree,
  isWithin,
  replayMoves,
  type TreeChange,
  type TreeIndex,
  type TreeMove,
  type TreeNode,
  type TreeTarget,
} from './model';
import { useLeaveGuard } from './useLeaveGuard';

/** What a save receives. */
export interface TreeSave<T> {
  /** Moves asked, in order: replay them with `replayMoves` on nodes loaded since. */
  moves: readonly TreeMove<T>[];
  changes: readonly TreeChange<T>[];
  /** Every known node at its new place, siblings in order. */
  nodes: readonly TreeNode<T>[];
}

export interface TreeMovesOptions<T> {
  /** Saved tree, as known now; it may change (refresh, lazy loading) while moves are pending. */
  nodes: readonly TreeNode<T>[];
  /**
   * Whether `node` may become a child of `parent` (`null`: root). Default: any branch, and the root.
   * A drop on itself or a descendant is always refused. `tree` is the current one, moves applied.
   */
  canDrop?: (node: TreeNode<T>, parent: TreeNode<T> | null, tree: TreeIndex<T>) => boolean;
  /**
   * Saves the moves and refreshes `nodes` before resolving. A rejection keeps the moves and shows
   * the problem in the bar.
   */
  save: (pending: TreeSave<T>) => Promise<unknown>;
  /** Search parameters whose change also leaves the tree (see `useLeaveGuard`). */
  leaveKeys?: readonly string[];
}

/** Moves of a tree kept locally until they are saved. */
export interface TreeMoves<T> {
  /** Nodes to show, moves applied. */
  nodes: TreeNode<T>[];
  changes: TreeChange<T>[];
  isMoved: (id: string) => boolean;
  /** Parent of a node, moves applied; `fallback` for a node that is neither loaded nor moved. */
  parentOf: (id: string, fallback: string | null) => string | null;
  canDropAt: (node: TreeNode<T>, target: TreeTarget) => boolean;
  /** Moves a node; ignored when `canDropAt` refuses. */
  move: (node: TreeNode<T>, target: TreeTarget) => void;
  save: () => void;
  cancel: () => void;
  isSaving: boolean;
  /** Error of the last save. */
  error: unknown;
}

/** Keeps the moves made in a `TreeView` until Save or Cancel, and guards the page meanwhile. */
export function useTreeMoves<T>({
  nodes: saved,
  canDrop = (_, parent) => parent === null || parent.isBranch === true,
  save,
  leaveKeys,
}: TreeMovesOptions<T>): TreeMoves<T> {
  const { t } = useTranslation();
  const [moves, setMoves] = useState<readonly TreeMove<T>[]>([]);
  const nodes = useMemo(() => replayMoves(saved, moves), [saved, moves]);
  const changes = useMemo(() => changesOf(saved, moves), [saved, moves]);
  const tree = useMemo(() => indexTree(nodes), [nodes]);
  const { byId } = tree;
  const movedIds = useMemo(() => new Set(changes.map((c) => c.node.id)), [changes]);
  const mutation = useMutation({
    mutationFn: save,
    onSuccess: () => {
      setMoves([]);
      toast.success(t('common.saved'));
    },
  });
  useLeaveGuard(changes.length > 0, leaveKeys);

  function canDropAt(node: TreeNode<T>, { parentId, anchor }: TreeTarget): boolean {
    if (node.canMove === false || mutation.isPending || anchor?.id === node.id) return false;
    const parent = parentId === null ? null : byId.get(parentId);
    if (parent === undefined || isWithin(byId, parentId, node.id)) return false;
    if (anchor) {
      const sibling = byId.get(anchor.id);
      if (sibling?.parentId !== parentId) return false;
      if ((sibling.group ?? 0) !== (node.group ?? 0)) return false;
    }
    return canDrop(node, parent, tree);
  }

  return {
    nodes,
    changes,
    isMoved: (id) => movedIds.has(id),
    parentOf: (id, fallback) => {
      const node = byId.get(id);
      return node ? node.parentId : fallback;
    },
    canDropAt,
    move: (node, target) => {
      if (!canDropAt(node, target)) return;
      mutation.reset();
      setMoves((current) => [...current, { node, target }]);
    },
    save: () => {
      if (changes.length > 0 && !mutation.isPending) mutation.mutate({ moves, changes, nodes });
    },
    cancel: () => {
      mutation.reset();
      setMoves([]);
    },
    isSaving: mutation.isPending,
    error: mutation.error,
  };
}
