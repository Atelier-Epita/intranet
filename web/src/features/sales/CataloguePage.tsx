import { type QueryKey, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import {
  type Column,
  DataTable,
  type DataTableProps,
  type RowAction,
} from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar, type FilterBarProps } from '../../components/FilterBar';
import { ToggleField } from '../../components/form/fields';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import type { Permission } from '../../lib/permissions';
import { NEW } from './access';

interface Resource {
  id: string;
  name: string;
  deleted_at?: string;
}

export interface CataloguePageProps<T> {
  /** Key of the texts and of the section. */
  resource: 'products' | 'promotions';
  /** Name of the form in the URL (`?modal=`). */
  overlay: string;
  permissions: { create: Permission; update: Permission; delete: Permission };
  /** Read-only users can open a row to see its details. */
  viewable?: boolean;
  remove: (id: string) => Promise<unknown>;
  restore: (id: string) => Promise<unknown>;
  /** Queries refreshed after a deletion or a restoration. */
  invalidate: QueryKey;
  /** Explains what the trash does, in the deletion dialog. */
  trashHint: string;
  trash: boolean;
  onTrash: (trash: boolean) => void;
  description?: string;
  /** Header buttons before the creation button. */
  actions?: ReactNode;
  search?: FilterBarProps['search'];
  filters?: ReactNode;
  onReset?: () => void;
  /** Right side of the filters (view switch). */
  end?: ReactNode;
  columns: Column<T>[];
  list: Pick<DataTableProps<T>, 'query' | 'pagination' | 'sort' | 'onSortChange'>;
  /** Selection and bulk actions. */
  selection?: Partial<DataTableProps<T>>;
  form: (props: { id?: string; onClose: () => void }) => ReactNode;
}

/** List of a soft-deletable catalogue resource: filters, trash, row actions and form modal. */
export function CataloguePage<T extends Resource>(props: CataloguePageProps<T>) {
  const { resource, permissions, viewable, invalidate, trash, onTrash, actions, search } = props;
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const modal = useRouteOverlay(props.overlay);
  const title = t(`sales.sections.${resource}`);
  const canCreate = can(permissions.create);
  const canUpdate = can(permissions.update);
  const canDelete = can(permissions.delete);
  const canOpen = canUpdate || viewable;
  const refresh = () => client.invalidateQueries({ queryKey: invalidate });

  const restore = (row: T) =>
    dialog.ask({
      title: t(`sales.${resource}.restoreConfirm`, { name: row.name }),
      confirmLabel: t('sales.restore'),
      success: t('sales.restored'),
      run: async () => {
        await props.restore(row.id);
        await refresh();
      },
    });
  const remove = (row: T) =>
    dialog.askDelete({
      title: t(`sales.${resource}.deleteConfirm`, { name: row.name }),
      description: props.trashHint,
      success: t('sales.deleted'),
      run: async () => {
        await props.remove(row.id);
        await refresh();
      },
    });

  function rowActions(row: T): RowAction[] {
    if (row.deleted_at) {
      return canDelete
        ? [{ id: 'restore', label: t('sales.restore'), onAction: () => restore(row) }]
        : [];
    }
    const items: RowAction[] = [];
    if (canOpen) {
      items.push({
        id: 'open',
        label: canUpdate ? t('common.edit') : t('sales.open'),
        onAction: () => modal.open({ id: row.id }),
      });
    }
    if (canDelete) {
      items.push({
        id: 'delete',
        label: t('common.delete'),
        destructive: true,
        onAction: () => remove(row),
      });
    }
    return items;
  }

  return (
    <section aria-labelledby={`${resource}-title`} data-ui>
      <PageHeader
        titleId={`${resource}-title`}
        title={title}
        description={props.description}
        actions={
          (actions || canCreate) && (
            <>
              {actions}
              {canCreate && (
                <Button iconLeading={Plus} size="md" onPress={() => modal.open({ id: NEW })}>
                  {t(`sales.${resource}.new`)}
                </Button>
              )}
            </>
          )
        }
      />
      {(search || canDelete) && (
        <FilterBar search={search} onReset={props.onReset} end={props.end}>
          {props.filters}
          {canDelete && <ToggleField label={t('sales.trash')} checked={trash} onChange={onTrash} />}
        </FilterBar>
      )}
      <DataTable<T>
        {...props.list}
        {...props.selection}
        label={title}
        columns={props.columns}
        getRowId={(row) => row.id}
        empty={
          <EmptyState compact title={t(`sales.${resource}.${trash ? 'trashEmpty' : 'empty'}`)} />
        }
        onRowAction={canOpen ? (row) => !row.deleted_at && modal.open({ id: row.id }) : undefined}
        rowActions={rowActions}
      />
      {dialog.element}
      {modal.isOpen &&
        modal.id &&
        props.form({ id: modal.id === NEW ? undefined : modal.id, onClose: modal.close })}
    </section>
  );
}
