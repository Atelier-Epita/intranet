import { cx } from '@ui/utils/cx';
import { AlertCircle } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { RowAction } from '../../components/data-table/RowActionsMenu';
import { StatusBadge } from '../../components/StatusBadge';
import { TreeView } from '../../components/tree/TreeView';
import type { TreeMoves } from '../../components/tree/useTreeMoves';
import type { TreeLine } from './lineOrder';

/** What the tree shows of a line. */
export interface LineSummary {
  quantity?: string;
  amount?: string;
  /** Something is wrong, or required and not filled in yet. */
  state?: 'error' | 'missing';
}

export interface LinesTreeProps<L extends TreeLine> {
  moves: TreeMoves<L>;
  /** Key of the line shown in the editor. */
  selected?: string;
  onSelect: (key: string) => void;
  summaryOf: (line: L) => LineSummary;
  rowActions: (line: L) => RowAction[];
}

/** Lines of a form and their options: collapse, reorder and move them, pick the one to edit. */
export function LinesTree<L extends TreeLine>(props: LinesTreeProps<L>) {
  const { moves, selected, onSelect, summaryOf, rowActions } = props;
  const { t } = useTranslation();
  // Kept instead of the open ones: a line that gets its first option opens by itself.
  const [collapsed, setCollapsed] = useState<ReadonlySet<string>>(new Set());
  const parents = [...new Set(moves.nodes.flatMap((n) => n.parentId ?? []))];
  return (
    <TreeView<L>
      label={t('sales.lines.tree')}
      nodes={moves.nodes}
      moves={moves}
      expanded={new Set(parents.filter((id) => !collapsed.has(id)))}
      onExpandedChange={(open) => setCollapsed(new Set(parents.filter((id) => !open.has(id))))}
      onAction={(node) => onSelect(node.id)}
      rowActions={(node) => rowActions(node.data)}
      rootLabel={t('sales.lines.root')}
      renderRow={(node) => {
        const { quantity, amount, state } = summaryOf(node.data);
        const current = node.id === selected;
        return (
          <span
            className={cx(
              'flex min-w-0 flex-1 items-center gap-2 border-l-3 py-1 pl-2 text-sm',
              current ? 'border-brand' : 'border-transparent',
            )}
          >
            <span className="flex min-w-0 flex-1 flex-col">
              <span className={cx('truncate text-primary', current && 'font-semibold')}>
                {node.label}
                {current && <span className="sr-only">{` (${t('sales.lines.editing')}) `}</span>}
              </span>
              <span className="flex flex-wrap items-center gap-x-2 text-tertiary text-xs tabular-nums">
                {quantity}
                {state === 'missing' && (
                  <StatusBadge tone="warning">{t('sales.lines.incomplete')}</StatusBadge>
                )}
                {state === 'error' && (
                  <span className="flex items-center gap-1 text-error-primary">
                    <AlertCircle className="size-3.5" aria-hidden="true" />
                    {t('sales.lines.toFix')}
                  </span>
                )}
              </span>
            </span>
            {amount && (
              <span className="shrink-0 text-right text-primary tabular-nums">{amount}</span>
            )}
          </span>
        );
      }}
    />
  );
}
