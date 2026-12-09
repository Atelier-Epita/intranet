import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteCategory, getCategory, listCategories, restoreCategory } from '../../api/sales';
import type { Category } from '../../api/salesTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { ToggleField } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions as P } from '../../lib/permissions';
import { useActionDialog } from '../finance/useActionDialog';
import { usePagedList } from '../finance/usePagedList';
import { NEW, salesKeys } from './access';
import { CategoryFormModal } from './CategoryFormModal';

/** Product categories and their attribute schemas. */
export function CategoriesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const modal = useRouteOverlay('category');
  const [trash, setTrash] = useState(false);
  const { query, pagination } = usePagedList(
    salesKeys.categories(),
    { deleted: trash || undefined },
    listCategories,
  );
  const canCreate = can(P.salesProductCreate);
  const canUpdate = can(P.salesProductUpdate);
  const canDelete = can(P.salesProductDelete);
  const refresh = () => client.invalidateQueries({ queryKey: salesKeys.all });

  const columns: Column<Category>[] = [
    {
      id: 'name',
      header: t('sales.categories.fields.name'),
      isRowHeader: true,
      cell: (c) => (
        <span className="block max-w-48 truncate font-medium sm:max-w-80">{c.name}</span>
      ),
    },
    {
      id: 'attributes',
      header: t('sales.categories.attributes'),
      cell: (c) =>
        c.attributes.length > 0 ? (
          <span className="block max-w-56 truncate text-tertiary sm:max-w-96">
            {c.attributes.map((a) => a.label).join(', ')}
          </span>
        ) : (
          '—'
        ),
    },
  ];

  const actions = (c: Category): RowAction[] => {
    if (c.deleted_at) {
      return canDelete
        ? [
            {
              id: 'restore',
              label: t('sales.restore'),
              onAction: () =>
                dialog.ask({
                  title: t('sales.categories.restoreConfirm', { name: c.name }),
                  confirmLabel: t('sales.restore'),
                  success: t('sales.restored'),
                  run: async () => {
                    await restoreCategory(c.id);
                    await refresh();
                  },
                }),
            },
          ]
        : [];
    }
    return [
      ...(canUpdate
        ? [{ id: 'edit', label: t('common.edit'), onAction: () => modal.open({ id: c.id }) }]
        : []),
      ...(canDelete
        ? [
            {
              id: 'delete',
              label: t('common.delete'),
              destructive: true,
              onAction: () =>
                dialog.ask({
                  title: t('sales.categories.deleteConfirm', { name: c.name }),
                  description: t('sales.categories.deleteHint'),
                  confirmLabel: t('common.delete'),
                  destructive: true,
                  success: t('sales.deleted'),
                  run: async () => {
                    await deleteCategory(c.id);
                    await refresh();
                  },
                }),
            },
          ]
        : []),
    ];
  };

  return (
    <section aria-labelledby="categories-title" data-ui>
      <PageHeader
        titleId="categories-title"
        title={t('sales.sections.categories')}
        description={t('sales.categories.intro')}
        actions={
          canCreate && (
            <Button iconLeading={Plus} size="md" onPress={() => modal.open({ id: NEW })}>
              {t('sales.categories.new')}
            </Button>
          )
        }
      />
      {canDelete && (
        <FilterBar onReset={trash ? () => setTrash(false) : undefined}>
          <ToggleField label={t('sales.trash')} checked={trash} onChange={setTrash} />
        </FilterBar>
      )}
      <DataTable<Category>
        label={t('sales.sections.categories')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(c) => c.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={
          <EmptyState
            compact
            title={t(trash ? 'sales.categories.trashEmpty' : 'sales.categories.empty')}
          />
        }
        onRowAction={canUpdate ? (c) => !c.deleted_at && modal.open({ id: c.id }) : undefined}
        rowActions={actions}
        pagination={pagination}
      />
      {dialog.element}
      {modal.isOpen && modal.id && (
        <CategoryLoader
          key={modal.id}
          id={modal.id === NEW ? undefined : modal.id}
          onClose={modal.close}
        />
      )}
    </section>
  );
}

function CategoryLoader({ id, onClose }: { id?: string; onClose: () => void }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.category(id ?? ''),
    queryFn: ({ signal }) => getCategory(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <CategoryFormModal onClose={onClose} />;
  if (query.data) return <CategoryFormModal category={query.data} onClose={onClose} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('sales.open')} size="lg">
      <QueryState query={query} lines={4}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}
