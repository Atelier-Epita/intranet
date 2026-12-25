import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { ChevronRight, DotsGrid } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { Button as AriaButton } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { useProblemMessage } from '../../app/ProblemAlert';
import { type RowAction, RowActionsMenu } from '../data-table/RowActionsMenu';
import { StatusBadge } from '../StatusBadge';

/** Children of a lazily loaded node; nothing is shown for `idle`. */
export interface TreeBranch {
  status: 'idle' | 'pending' | 'error' | 'success';
  error?: unknown;
  onRetry?: () => void;
  hasMore?: boolean;
  onLoadMore?: () => void;
  isLoadingMore?: boolean;
  /** Shown in place of the children of an empty node. */
  empty?: ReactNode;
}

const ROW = 'flex min-h-11 items-center gap-1 rounded-lg py-0.5 pr-1 pl-(--tree-indent)';

function Indented({ level, className, children }: IndentedProps) {
  return (
    <div
      className={cx(ROW, '[--tree-step:0.75rem] sm:[--tree-step:1.25rem]', className)}
      style={{ '--tree-indent': `calc(${level - 1} * var(--tree-step))` } as React.CSSProperties}
    >
      {children}
    </div>
  );
}

interface IndentedProps {
  level: number;
  className?: string;
  children: ReactNode;
}

/** Handle the keyboard drag starts from; React Aria wants one in every row of a movable tree. */
function DragHandle({ label, isDisabled }: { label: string; isDisabled: boolean }) {
  return (
    <AriaButton
      slot="drag"
      aria-label={isDisabled ? undefined : label}
      isDisabled={isDisabled}
      className={cx(
        'text-fg-quaternary outline-focus-ring hover:bg-secondary relative inline-flex h-8 w-6 shrink-0 cursor-grab items-center justify-center rounded-md focus-visible:outline-2 max-sm:hidden',
        isDisabled && 'invisible',
      )}
    >
      <DotsGrid className="size-4" aria-hidden="true" />
    </AriaButton>
  );
}

export interface TreeRowProps {
  label: string;
  level: number;
  isExpanded: boolean;
  hasChildren: boolean;
  /** The tree has drag handles. */
  movable: boolean;
  canDrag: boolean;
  isMoved: boolean;
  isDropTarget: boolean;
  isClickable: boolean;
  actions: RowAction[];
  children: ReactNode;
}

/** Row of a `TreeView`: handle, chevron, content of the caller and menu. */
export function TreeRow(props: TreeRowProps) {
  const { label, level, isExpanded, hasChildren, isMoved, isDropTarget } = props;
  const { t } = useTranslation();
  return (
    <Indented
      level={level}
      className={cx(
        (props.isClickable || hasChildren) && 'cursor-pointer',
        isMoved ? 'bg-brand-primary' : 'hover:bg-primary_hover',
        isDropTarget && 'bg-brand-primary ring-brand ring-2 ring-inset',
      )}
    >
      {props.movable && (
        <DragHandle label={t('ui.tree.drag', { name: label })} isDisabled={!props.canDrag} />
      )}
      {hasChildren ? (
        <AriaButton
          slot="chevron"
          // React Aria adds the name of the row.
          aria-label={t(isExpanded ? 'ui.tree.collapse' : 'ui.tree.expand')}
          className="touch-target text-fg-quaternary hover:bg-secondary relative inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-md"
        >
          <ChevronRight
            className={cx('size-4 transition-transform', isExpanded && 'rotate-90')}
            aria-hidden="true"
          />
        </AriaButton>
      ) : (
        <span className="size-8 shrink-0" aria-hidden="true" />
      )}
      <div className="flex min-w-0 flex-1 items-center gap-2">{props.children}</div>
      {isMoved && (
        <StatusBadge tone="brand" className="shrink-0">
          {t('ui.tree.moved')}
        </StatusBadge>
      )}
      <RowActionsMenu actions={props.actions} label={t('ui.tree.actions', { name: label })} />
    </Indented>
  );
}

/** Line under a lazily loaded node: loading, error, empty or next page. */
export function BranchRow({
  branch,
  kind,
  level,
  movable,
}: {
  branch: TreeBranch;
  kind: 'pending' | 'error' | 'empty' | 'more';
  level: number;
  movable: boolean;
}) {
  const { t } = useTranslation();
  const problem = useProblemMessage();
  return (
    <Indented level={level} className="text-tertiary text-sm">
      {movable && <DragHandle label="" isDisabled />}
      <span className="size-8 shrink-0" aria-hidden="true" />
      {kind === 'pending' && t('common.loading')}
      {kind === 'empty' && branch.empty}
      {kind === 'error' && (
        <span className="flex flex-wrap items-center gap-x-3">
          <span className="text-error-primary">{problem(branch.error)}</span>
          {branch.onRetry && (
            <Button color="link-color" size="sm" onPress={branch.onRetry}>
              {t('common.retry')}
            </Button>
          )}
        </span>
      )}
      {kind === 'more' && (
        <Button
          color="link-color"
          size="sm"
          isLoading={branch.isLoadingMore}
          showTextWhileLoading
          onPress={branch.onLoadMore}
        >
          {t('ui.tree.loadMore')}
        </Button>
      )}
    </Indented>
  );
}
