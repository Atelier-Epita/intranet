import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, Upload01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteProduct, exportProducts, listProducts, restoreProduct } from '../../api/sales';
import {
  type BulkAction,
  PRODUCT_KINDS,
  type Product,
  type ProductFilters,
} from '../../api/salesTypes';
import type { PageParams } from '../../api/types';
import { useProblemMessage } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { saveDownload } from '../../lib/download';
import { Permissions as P } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSearch, useUrlSort, useUrlToggle } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { salesKeys } from './access';
import { CataloguePage } from './CataloguePage';
import { CatalogueViewSwitch } from './CatalogueViewSwitch';
import { categoryOptions } from './categoryTree';
import { ProductBulkModal } from './ProductBulkModal';
import { ProductFormModal } from './ProductFormModal';
import { ProductImportModal } from './ProductImportModal';
import { useProductColumns } from './productColumns';
import { useAllCategories } from './queries';

/** Product catalogue: search, filters, trash, bulk actions, CSV import / export. */
export function ProductsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const problem = useProblemMessage();
  const importModal = useRouteOverlay('import');
  const { text, setText, q } = useUrlSearch();
  const [kind, setKind] = useUrlFilter('kind');
  const [category, setCategory] = useUrlFilter('category');
  const [active, setActive] = useUrlFilter('active');
  const [trash, setTrash] = useUrlToggle('deleted');
  const sort = useUrlSort('name');
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [bulk, setBulk] = useState<BulkAction | null>(null);
  const filters = {
    q,
    kind,
    category_id: category,
    descendants: category ? true : undefined,
    active,
    deleted: trash || undefined,
    sort: sort.order,
  } as ProductFilters & PageParams;
  const list = usePagedList(salesKeys.products(), filters, listProducts);
  const categories = useAllCategories();
  const columns = useProductColumns((id) => categories.find((c) => c.id === id)?.name ?? '—');
  const exporting = useMutation({
    mutationFn: async () => saveDownload(await exportProducts()),
    onError: (err) => toast.error(problem(err)),
  });

  const canImport = can(P.salesProductCreate) && can(P.salesProductUpdate);
  const bulkChoices: BulkAction[] = [];
  if (!trash && can(P.salesProductUpdate)) {
    bulkChoices.push('activate', 'deactivate', 'set_category');
  }
  if (can(P.salesProductDelete)) bulkChoices.push(trash ? 'restore' : 'delete');

  function reset() {
    setText('');
    setKind('');
    setCategory('');
    setActive('');
    setTrash(false);
  }

  return (
    <>
      <CataloguePage<Product>
        resource="products"
        overlay="product"
        permissions={{
          create: P.salesProductCreate,
          update: P.salesProductUpdate,
          delete: P.salesProductDelete,
        }}
        viewable
        remove={deleteProduct}
        restore={restoreProduct}
        invalidate={salesKeys.products()}
        trashHint={t('sales.trashHint')}
        trash={trash}
        onTrash={setTrash}
        actions={
          <>
            <Button
              color="secondary"
              size="md"
              iconLeading={Download01}
              className="max-sm:hidden"
              isLoading={exporting.isPending}
              onPress={() => exporting.mutate()}
            >
              {t('sales.export')}
            </Button>
            {canImport && (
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
          </>
        }
        search={{
          value: text,
          onChange: setText,
          label: t('sales.products.search'),
          placeholder: t('sales.products.searchPlaceholder'),
          count: list.query.data?.items.length,
        }}
        onReset={text || kind || category || active || trash ? reset : undefined}
        end={<CatalogueViewSwitch />}
        filters={
          <>
            <FilterSelect
              label={t('sales.products.fields.kind')}
              value={kind}
              onChange={setKind}
              options={PRODUCT_KINDS.map((k) => ({ id: k, label: t(`sales.kinds.${k}`) }))}
            />
            <FilterSelect
              label={t('sales.products.fields.category_id')}
              value={category}
              onChange={setCategory}
              options={categoryOptions(categories)}
            />
            <FilterSelect
              label={t('sales.products.fields.active')}
              value={active}
              onChange={setActive}
              options={[
                { id: 'true', label: t('sales.products.active') },
                { id: 'false', label: t('sales.products.inactive') },
              ]}
            />
          </>
        }
        columns={columns}
        list={{ ...list, ...sort.table }}
        selection={
          bulkChoices.length > 0
            ? {
                selectedIds: selected,
                onSelectionChange: setSelected,
                bulkActions: () =>
                  bulkChoices.map((action) => (
                    <Button
                      key={action}
                      size="sm"
                      color={action === 'delete' ? 'secondary-destructive' : 'secondary'}
                      onPress={() => setBulk(action)}
                    >
                      {t(`sales.bulk.actions.${action}`)}
                    </Button>
                  )),
              }
            : undefined
        }
        form={(form) => <ProductFormModal key={form.id} {...form} />}
      />
      <ProductBulkModal
        action={bulk}
        ids={[...selected]}
        categories={categories}
        onClose={() => setBulk(null)}
        onDone={() => setSelected(new Set())}
      />
      {canImport && <ProductImportModal />}
    </>
  );
}
