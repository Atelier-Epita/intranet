import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react';
import {
  DropIndicator,
  type ItemDropTarget,
  Tree,
  TreeItem,
  TreeItemContent,
  useDragAndDrop,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { RowAction } from '../data-table/RowActionsMenu';
import { MoveDialog } from './MoveDialog';
import { indexTree, type TreeNode, type TreeTarget } from './model';
import { BranchRow, type TreeBranch, TreeRow } from './TreeRow';
import type { TreeMoves } from './useTreeMoves';

export interface TreeRowContext {
  /** 1 for a root. */
  level: number;
  isExpanded: boolean;
  /** Its place is not saved yet. */
  isMoved: boolean;
}

export interface TreeViewProps<T> {
  /** Accessible name. */
  label: string;
  /** Pass `moves.nodes` when the tree is movable. */
  nodes: readonly TreeNode<T>[];
  /** Content of a row, in a flex line that may shrink (`min-w-0 truncate` on long texts). */
  renderRow: (node: TreeNode<T>, context: TreeRowContext) => ReactNode;
  /** "⋮" menu of a row ("Move to…" is added to the movable ones). */
  rowActions?: (node: TreeNode<T>) => RowAction[];
  /** Click or Enter on a row; without it, a row with children opens and closes. */
  onAction?: (node: TreeNode<T>) => void;
  /** Open nodes when the caller controls them (lazy loading). */
  expanded?: ReadonlySet<string>;
  onExpandedChange?: (expanded: Set<string>) => void;
  /** Open at first when not controlled (default: everything). */
  defaultExpanded?: 'all' | readonly string[];
  /** Nodes opened by "Expand all" (default: every node with children). */
  expandable?: readonly string[];
  /** State of the children of an open node loaded on demand. */
  branch?: (node: TreeNode<T>) => TreeBranch | undefined;
  /** From `useTreeMoves`: adds drag and drop and "Move to…". Always pass it or never. */
  moves?: TreeMoves<T>;
  /** No drag and drop for now, e.g. in search results; "Move to…" stays. */
  dragDisabled?: boolean;
  /** Name of the top level in "Move to…". */
  rootLabel?: string;
  /** Controls on the line of "Expand all" / "Collapse all". */
  toolbar?: ReactNode;
  /** Shown instead of the tree when there is no node. */
  empty?: ReactNode;
  className?: string;
}

const toStrings = (keys: Iterable<unknown>) => new Set([...keys].map(String));

/** Collapsible tree (React Aria): arrows, typeahead, lazy children, drag and drop with any device. */
export function TreeView<T>(props: TreeViewProps<T>) {
  const { nodes, moves, onAction } = props;
  const { t } = useTranslation();
  const { byId, children } = useMemo(() => indexTree(nodes), [nodes]);
  const parents = useMemo(
    () => nodes.filter((n) => n.isBranch || children.has(n.id)).map((n) => n.id),
    [nodes, children],
  );
  // `null`: everything open, nodes arriving later included.
  const [own, setOwn] = useState<ReadonlySet<string> | null>(() =>
    props.defaultExpanded && props.defaultExpanded !== 'all'
      ? new Set(props.defaultExpanded)
      : null,
  );
  const expanded = props.expanded ?? own ?? new Set(parents);
  const setExpanded = (next: Set<string>) => {
    if (!props.expanded) setOwn(next);
    props.onExpandedChange?.(next);
  };
  const expandable = props.expandable ?? parents;

  const [moving, setMoving] = useState<TreeNode<T> | null>(null);
  const root = useRef<HTMLDivElement>(null);
  const [focused, setFocused] = useState<{ id: string }>();
  // A moved row is another element: the focus follows it once the dialog gave it back.
  useEffect(() => {
    if (!focused) return;
    const timer = setTimeout(() => {
      const rows = root.current?.querySelectorAll<HTMLElement>('[data-key]') ?? [];
      [...rows].find((row) => row.dataset.key === focused.id)?.focus();
    }, 100);
    return () => clearTimeout(timer);
  }, [focused]);

  function move(node: TreeNode<T>, target: TreeTarget) {
    moves?.move(node, target);
    if (target.parentId !== null && !expanded.has(target.parentId)) {
      setExpanded(new Set([...expanded, target.parentId]));
    }
  }

  function targetOf({ key, dropPosition }: ItemDropTarget): TreeTarget | undefined {
    const over = byId.get(String(key));
    if (!over) return undefined;
    if (dropPosition === 'on') return { parentId: over.id };
    return { parentId: over.parentId, anchor: { id: over.id, side: dropPosition } };
  }

  // The drop rule of React Aria does not get the dragged rows.
  const dragged = useRef<TreeNode<T>[]>([]);
  const { dragAndDropHooks } = useDragAndDrop({
    isDisabled: !moves || props.dragDisabled || moves.isSaving,
    getItems: (keys) => {
      dragged.current = [...keys].flatMap((key) => byId.get(String(key)) ?? []);
      if (dragged.current.some((n) => n.canMove === false)) return [];
      return dragged.current.map((n) => ({ 'text/plain': n.label }));
    },
    getDropOperation: (target) => {
      const place = target.type === 'item' ? targetOf(target) : undefined;
      const ok =
        place &&
        dragged.current.length > 0 &&
        dragged.current.every((n) => moves?.canDropAt(n, place));
      return ok ? 'move' : 'cancel';
    },
    onMove: ({ keys, target }) => {
      const place = targetOf(target);
      for (const key of keys) {
        const node = byId.get(String(key));
        if (node && place) move(node, place);
      }
    },
    renderDropIndicator: (target) => (
      <DropIndicator
        target={target}
        className={({ isDropTarget }) =>
          cx(
            'pointer-events-none z-10 -my-px ml-[calc((var(--tree-item-level,1)-1)*1.25rem)] h-0.5 rounded-full',
            isDropTarget && 'text-primary bg-current',
          )
        }
      />
    ),
  });

  const list = children.get(null) ?? [];
  if (nodes.length === 0) return <>{props.empty}</>;

  const actionsOf = (node: TreeNode<T>): RowAction[] => {
    const actions = props.rowActions?.(node) ?? [];
    if (!moves || node.canMove === false) return actions;
    const moveTo = {
      id: 'tree:move',
      label: t('ui.tree.moveTo'),
      isDisabled: moves.isSaving,
      onAction: () => setMoving(node),
    };
    // Destructive actions stay last.
    const at = actions.findIndex((a) => a.destructive);
    return at < 0 ? [...actions, moveTo] : actions.toSpliced(at, 0, moveTo);
  };

  const placeholder = (node: TreeNode<T>, branch: TreeBranch, count: number) => {
    let kind: 'pending' | 'error' | 'empty' | 'more' | undefined;
    if (branch.status === 'pending' || branch.status === 'error') kind = branch.status;
    else if (branch.status === 'success' && branch.hasMore) kind = 'more';
    else if (branch.status === 'success' && count === 0 && branch.empty) kind = 'empty';
    if (!kind) return null;
    const shown = kind;
    const text = {
      pending: t('common.loading'),
      error: t('common.errorTitle'),
      empty: typeof branch.empty === 'string' ? branch.empty : node.label,
      more: t('ui.tree.loadMore'),
    }[kind];
    return (
      <TreeItem
        // Another kind of line is another row: React Aria refuses to rename one.
        key={`${node.id}:${kind}`}
        id={`${node.id}:${kind}`}
        textValue={text}
        className="focus-visible:ring-brand rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-inset"
      >
        <TreeItemContent>
          {({ level }) => (
            <BranchRow branch={branch} kind={shown} level={level} movable={Boolean(moves)} />
          )}
        </TreeItemContent>
      </TreeItem>
    );
  };

  const item = (node: TreeNode<T>): ReactNode => {
    const below = children.get(node.id) ?? [];
    const open = expanded.has(node.id);
    const branch = open ? props.branch?.(node) : undefined;
    const isMoved = moves?.isMoved(node.id) ?? false;
    const hasChildren = below.length > 0 || node.isBranch === true;
    return (
      <TreeItem
        key={node.id}
        id={node.id}
        textValue={node.label}
        hasChildItems={hasChildren}
        className={({ isFocusVisible, isDragging }) =>
          cx(
            'rounded-lg outline-none',
            isFocusVisible && 'ring-brand ring-2 ring-inset',
            isDragging && 'opacity-50',
          )
        }
      >
        <TreeItemContent>
          {({ level, isExpanded, isDropTarget }) => (
            <TreeRow
              label={node.label}
              level={level}
              isExpanded={isExpanded}
              hasChildren={hasChildren}
              movable={Boolean(moves)}
              canDrag={node.canMove !== false && !props.dragDisabled && !moves?.isSaving}
              isMoved={isMoved}
              isDropTarget={isDropTarget === true}
              isClickable={Boolean(onAction)}
              actions={actionsOf(node)}
            >
              {props.renderRow(node, { level, isExpanded, isMoved })}
            </TreeRow>
          )}
        </TreeItemContent>
        {open && below.map(item)}
        {branch && placeholder(node, branch, below.length)}
      </TreeItem>
    );
  };

  return (
    <div className={props.className} data-ui>
      {(props.toolbar || expandable.length > 0) && (
        <div className="mb-2 flex flex-wrap items-center gap-x-4 gap-y-1">
          {props.toolbar}
          {expandable.length > 0 && (
            <div className="ml-auto flex gap-4">
              <Button
                color="link-gray"
                size="sm"
                isDisabled={expandable.every((id) => expanded.has(id))}
                onPress={() => setExpanded(new Set([...expanded, ...expandable]))}
              >
                {t('ui.tree.expandAll')}
              </Button>
              <Button
                color="link-gray"
                size="sm"
                isDisabled={!parents.some((id) => expanded.has(id))}
                onPress={() => setExpanded(new Set())}
              >
                {t('ui.tree.collapseAll')}
              </Button>
            </div>
          )}
        </div>
      )}
      <Tree
        ref={root}
        aria-label={props.label}
        expandedKeys={expanded}
        onExpandedChange={(keys) => setExpanded(toStrings(keys))}
        onAction={
          onAction &&
          ((key) => {
            const node = byId.get(String(key));
            if (node) onAction(node);
          })
        }
        dragAndDropHooks={moves ? dragAndDropHooks : undefined}
        className="bg-primary outline-focus-ring ring-secondary flex flex-col gap-0.5 rounded-xl p-1.5 ring-1 focus-visible:outline-2"
      >
        {list.map(item)}
      </Tree>
      {moving && moves && (
        <MoveDialog
          node={moving}
          moves={moves}
          rootLabel={props.rootLabel}
          onClose={() => setMoving(null)}
          onMove={(target) => {
            move(moving, target);
            setMoving(null);
            setFocused({ id: moving.id });
          }}
        />
      )}
    </div>
  );
}
