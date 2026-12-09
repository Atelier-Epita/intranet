import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, Plus, Upload01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  deleteProduct,
  exportProducts,
  listCategories,
  listProducts,
  restoreProduct,
} from '../../api/sales';
import {
  type BulkAction,
  PRODUCT_KINDS,
  type Product,
  type ProductFilters,
  type ProductKind,
} from '../../api/salesTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField, ToggleField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { toast } from '../../components/toast';
import { saveDownload } from '../../lib/download';
import { Permissions as P } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { useActionDialog } from '../finance/useActionDialog';
import { usePagedList } from '../finance/usePagedList';
import { NEW, salesKeys } from './access';
import { ProductBulkModal } from './ProductBulkModal';
import { ProductFormModal } from './ProductFormModal';
import { ProductImportModal } from './ProductImportModal';
import { useProductColumns } from './productColumns';

const ALL = 'all';

/** Product catalogue: search, filters, trash, bulk actions, CSV import / export. */
export function ProductsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const problem = useProblemMessage();
  const dialog = useActionDialog();
  const modal = useRouteOverlay('product');
  const importModal = useRouteOverlay('import');
  const [search, setSearch] = useState('');
  const [kind, setKind] = useState<ProductKind | ''>('');
  const [category, setCategory] = useState('');
  const [active, setActive] = useState<'' | 'true' | 'false'>('');
  const [trash, setTrash] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [bulk, setBulk] = useState<BulkAction | null>(null);
  const [exporting, setExporting] = useState(false);
  const q = useDebouncedValue(search.trim(), 300);
  const filters: ProductFilters = {
    q: q.length >= 2 ? q : undefined,
    kind: kind || undefined,
    category_id: category || undefined,
    active: active || undefined,
    deleted: trash || undefined,
  };
  const { query, pagination } = usePagedList(salesKeys.products(), filters, listProducts);
  const categories = useQuery({
    queryKey: [...salesKeys.categories(), 'all'],
    queryFn: ({ signal }) => listCategories({ limit: 200 }, signal),
  });
  const categoryName = (id?: string) =>
    categories.data?.items.find((c) => c.id === id)?.name ?? '—';

  const canCreate = can(P.salesProductCreate);
  const canUpdate = can(P.salesProductUpdate);
  const canDelete = can(P.salesProductDelete);
  const bulkChoices: BulkAction[] = trash
    ? canDelete
      ? ['restore']
      : []
    : [
        ...(canUpdate ? (['activate', 'deactivate', 'set_category'] as const) : []),
        ...(canDelete ? (['delete'] as const) : []),
      ];

  const refresh = () => client.invalidateQueries({ queryKey: salesKeys.products() });

  async function onExport() {
    setExporting(true);
    try {
      saveDownload(await exportProducts());
    } catch (err) {
      toast.error(problem(err));
    } finally {
      setExporting(false);
    }
  }

  const columns = useProductColumns(categoryName);

  const actions = (p: Product): RowAction[] => {
    if (p.deleted_at) {
      return canDelete
        ? [
            {
              id: 'restore',
              label: t('sales.restore'),
              onAction: () =>
                dialog.ask({
                  title: t('sales.products.restoreConfirm', { name: p.name }),
                  confirmLabel: t('sales.restore'),
                  success: t('sales.restored'),
                  run: async () => {
                    await restoreProduct(p.id);
                    await refresh();
                  },
                }),
            },
          ]
        : [];
    }
    return [
      {
        id: 'open',
        label: canUpdate ? t('common.edit') : t('sales.open'),
        onAction: () => modal.open({ id: p.id }),
      },
      ...(canDelete
        ? [
            {
              id: 'delete',
              label: t('common.delete'),
              destructive: true,
              onAction: () =>
                dialog.ask({
                  title: t('sales.products.deleteConfirm', { name: p.name }),
                  description: t('sales.trashHint'),
                  confirmLabel: t('common.delete'),
                  destructive: true,
                  success: t('sales.deleted'),
                  run: async () => {
                    await deleteProduct(p.id);
                    await refresh();
                  },
                }),
            },
          ]
        : []),
    ];
  };

  const filtered = Boolean(search || kind || category || active || trash);
  return (
    <section aria-labelledby="products-title" data-ui>
      <PageHeader
        titleId="products-title"
        title={t('sales.sections.products')}
        actions={
          <>
            <Button
              color="secondary"
              size="md"
              iconLeading={Download01}
              className="max-sm:hidden"
              isLoading={exporting}
              onPress={onExport}
            >
              {t('sales.export')}
            </Button>
            {canCreate && canUpdate && (
              <Button
                color="secondary"
                size="md"
                iconLeading={Upload01}
                className="max-sm:hidden"
                onPress={() => importModal.open()}
              >
                {t('sales.import.open')}
              </Button>
            )}
            {canCreate && (
              <Button iconLeading={Plus} size="md" onPress={() => modal.open({ id: NEW })}>
                {t('sales.products.new')}
              </Button>
            )}
          </>
        }
      />
      <FilterBar
        search={{
          value: search,
          onChange: setSearch,
          label: t('sales.products.search'),
          placeholder: t('sales.products.searchPlaceholder'),
          count: query.data?.items.length,
        }}
        onReset={
          filtered
            ? () => {
                setSearch('');
                setKind('');
                setCategory('');
                setActive('');
                setTrash(false);
              }
            : undefined
        }
      >
        <SelectField
          label={t('sales.products.fields.kind')}
          value={kind || ALL}
          onChange={(k) => setKind(k === ALL ? '' : (k as ProductKind))}
          options={[
            { id: ALL, label: t('sales.all') },
            ...PRODUCT_KINDS.map((k) => ({ id: k, label: t(`sales.kinds.${k}`) })),
          ]}
        />
        <SelectField
          label={t('sales.products.fields.category_id')}
          value={category || ALL}
          onChange={(c) => setCategory(c === ALL ? '' : c)}
          options={[
            { id: ALL, label: t('sales.all') },
            ...(categories.data?.items ?? []).map((c) => ({ id: c.id, label: c.name })),
          ]}
        />
        <SelectField
          label={t('sales.products.fields.active')}
          value={active || ALL}
          onChange={(a) => setActive(a === ALL ? '' : (a as 'true' | 'false'))}
          options={[
            { id: ALL, label: t('sales.all') },
            { id: 'true', label: t('sales.products.active') },
            { id: 'false', label: t('sales.products.inactive') },
          ]}
        />
        {canDelete && <ToggleField label={t('sales.trash')} checked={trash} onChange={setTrash} />}
      </FilterBar>
      <DataTable<Product>
        label={t('sales.sections.products')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(p) => p.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={
          <EmptyState
            compact
            title={t(trash ? 'sales.products.trashEmpty' : 'sales.products.empty')}
          />
        }
        onRowAction={(p) => !p.deleted_at && modal.open({ id: p.id })}
        rowActions={actions}
        selectedIds={bulkChoices.length > 0 ? selected : undefined}
        onSelectionChange={bulkChoices.length > 0 ? setSelected : undefined}
        bulkActions={() =>
          bulkChoices.map((action) => (
            <Button
              key={action}
              size="sm"
              color={action === 'delete' ? 'secondary-destructive' : 'secondary'}
              onPress={() => setBulk(action)}
            >
              {t(`sales.bulk.actions.${action}`)}
            </Button>
          ))
        }
        pagination={pagination}
      />
      {dialog.element}
      <ProductBulkModal
        action={bulk}
        ids={[...selected]}
        categories={categories.data?.items ?? []}
        onClose={() => setBulk(null)}
        onDone={() => setSelected(new Set())}
      />
      {modal.isOpen && modal.id && (
        <ProductFormModal
          key={modal.id}
          id={modal.id === NEW ? undefined : modal.id}
          onClose={modal.close}
        />
      )}
      {canCreate && canUpdate && <ProductImportModal />}
    </section>
  );
}
