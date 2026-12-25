import { Table, TableCard } from '@ui/application/table/table';
import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';
import type { Key, Selection, SortDescriptor } from 'react-aria-components';
import { TableBody as AriaTableBody } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { Page } from '../../api/types';
import { ProblemAlert } from '../../app/ProblemAlert';
import { EmptyState } from '../EmptyState';
import { Pagination, type PaginationProps } from '../Pagination';
import { BulkBar } from './BulkBar';
import { type RowAction, RowActionsMenu } from './RowActionsMenu';

export type { RowAction } from './RowActionsMenu';

/** Table width under which a column is hidden (secondary information when room is short). */
export type HideBelow = 'sm' | 'md' | 'lg' | 'xl';

const HIDE: Record<HideBelow, string> = {
  sm: '@max-lg:hidden',
  md: '@max-[38rem]:hidden',
  lg: '@max-2xl:hidden',
  xl: '@max-[52rem]:hidden',
};

export interface Column<T> {
  id: string;
  header: string;
  cell: (row: T) => ReactNode;
  /**
   * Sortable by the server under the name `id`, on the tables given `onSortChange` (see
   * `useUrlSort`).
   */
  sortable?: boolean;
  /** Names the row for assistive technologies (exactly one column should set it). */
  isRowHeader?: boolean;
  hideBelow?: HideBelow;
  className?: string;
}

export interface Sort {
  column: string;
  direction: 'ascending' | 'descending';
}

/** The part of a TanStack query the table reads: a page of rows, or a plain list. */
export interface RowsQuery<T> {
  data?: Page<T> | readonly T[];
  isPending: boolean;
  error: unknown;
  refetch: () => unknown;
}

export interface DataTableProps<T> {
  /** Accessible name of the table. */
  label: string;
  columns: readonly Column<T>[];
  /** Loading, error and retry states, and the rows unless `rows` is given. */
  query?: RowsQuery<T>;
  rows?: readonly T[];
  getRowId: (row: T) => string;
  /** Shown when `rows` is empty (defaults to a generic empty state). */
  empty?: ReactNode;
  sort?: Sort;
  /** Makes the `sortable` columns sort the list when their header is clicked. */
  onSortChange?: (sort: Sort) => void;
  /** Row click / Enter (e.g. open the detail modal). */
  onRowAction?: (row: T) => void;
  rowActions?: (row: T) => RowAction[];
  /** Enables checkbox selection; `bulkActions` renders the actions for the selected IDs. */
  selectedIds?: ReadonlySet<string>;
  onSelectionChange?: (ids: Set<string>) => void;
  bulkActions?: (ids: Set<string>) => ReactNode;
  pagination?: PaginationProps;
  /** Card header content (title, filters…) rendered above the table. */
  header?: ReactNode;
  size?: 'sm' | 'md';
}

/**
 * Data table (Untitled UI on React Aria): column definitions, server sorting, row click,
 * row action menu, bulk selection, cursor pagination and loading / empty / error states.
 * Scrolls horizontally on narrow screens; use `hideBelow` for secondary columns.
 */
export function DataTable<T>({
  label,
  columns,
  query,
  rows = query?.data && ('items' in query.data ? query.data.items : query.data),
  getRowId,
  empty,
  sort,
  onSortChange,
  onRowAction,
  rowActions,
  selectedIds,
  onSelectionChange,
  bulkActions,
  pagination,
  header,
  size = 'sm',
}: DataTableProps<T>) {
  const { t } = useTranslation();
  const items = (rows ?? []).map((row) => ({ id: getRowId(row), row }));
  const byId = new Map(items.map((item) => [item.id, item.row]));
  const selectable = selectedIds !== undefined && onSelectionChange !== undefined;
  const allColumns: readonly Column<T>[] = rowActions
    ? [...columns, { id: ACTIONS_ID, header: '', cell: () => null, className: 'w-12 text-right' }]
    : columns;

  function onSelection(selection: Selection) {
    onSelectionChange?.(
      new Set(selection === 'all' ? items.map((i) => i.id) : [...selection].map(String)),
    );
  }

  return (
    <TableCard.Root size={size} className="@container" data-ui>
      {header}
      {selectable && selectedIds.size > 0 && (
        <BulkBar count={selectedIds.size} onClear={() => onSelectionChange(new Set())}>
          {bulkActions?.(new Set(selectedIds))}
        </BulkBar>
      )}
      {query?.error ? (
        <div className="p-4">
          <ProblemAlert error={query.error} onRetry={() => query.refetch()} />
        </div>
      ) : (
        <Table
          aria-label={label}
          size={size}
          sortDescriptor={sort as SortDescriptor | undefined}
          onSortChange={(d) =>
            onSortChange?.({ column: String(d.column), direction: d.direction ?? 'ascending' })
          }
          selectionMode={selectable ? 'multiple' : 'none'}
          selectionBehavior={selectable ? 'toggle' : undefined}
          selectedKeys={selectable ? new Set<Key>(selectedIds) : undefined}
          onSelectionChange={selectable ? onSelection : undefined}
          onRowAction={
            onRowAction
              ? (key) => {
                  const row = byId.get(String(key));
                  if (row !== undefined) onRowAction(row);
                }
              : undefined
          }
        >
          <Table.Header columns={allColumns}>
            {(column) => (
              <Table.Head
                id={column.id}
                label={column.header}
                aria-label={column.id === ACTIONS_ID ? t('ui.table.rowActions') : undefined}
                isRowHeader={column.isRowHeader}
                allowsSorting={column.sortable && onSortChange !== undefined}
                className={cx(column.hideBelow && HIDE[column.hideBelow], column.className)}
              />
            )}
          </Table.Header>
          <AriaTableBody
            items={items}
            dependencies={[columns, rowActions]}
            renderEmptyState={() =>
              query?.isPending ? (
                <TableSkeleton label={t('ui.table.loading')} />
              ) : (
                (empty ?? <EmptyState title={t('ui.table.empty')} compact />)
              )
            }
          >
            {(item) => (
              <Table.Row id={item.id} columns={allColumns}>
                {(column) => (
                  <Table.Cell
                    className={cx(
                      column.hideBelow && HIDE[column.hideBelow],
                      column.isRowHeader && 'text-primary font-medium',
                      column.className,
                    )}
                  >
                    {column.id === ACTIONS_ID && rowActions ? (
                      <RowActionsMenu actions={rowActions(item.row)} />
                    ) : (
                      column.cell(item.row)
                    )}
                  </Table.Cell>
                )}
              </Table.Row>
            )}
          </AriaTableBody>
        </Table>
      )}
      {pagination && <Pagination {...pagination} className="border-secondary border-t px-4" />}
    </TableCard.Root>
  );
}

const ACTIONS_ID = '__actions';

function TableSkeleton({ label }: { label: string }) {
  return (
    <div role="status" aria-busy="true" className="flex flex-col gap-3 px-5 py-4">
      <span className="sr-only">{label}</span>
      {[0, 1, 2, 3].map((i) => (
        <span key={i} aria-hidden="true" className="bg-tertiary h-4 animate-pulse rounded" />
      ))}
    </div>
  );
}
