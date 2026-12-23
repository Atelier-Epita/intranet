import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteCategory, getCategory, listCategories, restoreCategory } from '../../api/sales';
import type { Category } from '../../api/salesTypes';
import type { Column } from '../../components/data-table/DataTable';
import { LoadedForm } from '../../components/form/LoadedForm';
import { Permissions as P } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { salesKeys } from './access';
import { CataloguePage } from './CataloguePage';
import { CategoryFormModal } from './CategoryFormModal';
import { useAllCategories } from './queries';

/** Product categories and their attribute schemas. */
export function CategoriesPage() {
  const { t } = useTranslation();
  const [trash, setTrash] = useState(false);
  const list = usePagedList(
    salesKeys.categories(),
    { deleted: trash || undefined },
    listCategories,
  );
  const categories = useAllCategories();
  const columns: Column<Category>[] = [
    {
      id: 'name',
      header: t('sales.categories.fields.name'),
      isRowHeader: true,
      cell: (c) => (
        <span className="block max-w-[max(12rem,30cqi)] truncate font-medium">{c.name}</span>
      ),
    },
    {
      id: 'parent',
      header: t('sales.categories.fields.parent_id'),
      hideBelow: 'sm',
      cell: (c) => categories.find((p) => p.id === c.parent_id)?.name ?? '—',
    },
    {
      id: 'attributes',
      header: t('sales.categories.attributes'),
      cell: (c) =>
        c.attributes.length > 0 ? (
          <span className="block max-w-[max(14rem,30cqi)] truncate text-tertiary">
            {c.attributes.map((a) => a.label).join(', ')}
          </span>
        ) : (
          '—'
        ),
    },
  ];
  return (
    <CataloguePage<Category>
      resource="categories"
      overlay="category"
      permissions={{
        create: P.salesProductCreate,
        update: P.salesProductUpdate,
        delete: P.salesProductDelete,
      }}
      remove={deleteCategory}
      restore={restoreCategory}
      invalidate={salesKeys.all}
      trashHint={t('sales.categories.deleteHint')}
      trash={trash}
      onTrash={setTrash}
      onReset={trash ? () => setTrash(false) : undefined}
      description={t('sales.categories.intro')}
      columns={columns}
      list={list}
      form={({ id, onClose }) => (
        <LoadedForm
          key={id}
          id={id}
          queryKey={salesKeys.category}
          load={getCategory}
          onClose={onClose}
          title={t('sales.open')}
          size="lg"
          lines={4}
        >
          {(category) => <CategoryFormModal category={category} onClose={onClose} />}
        </LoadedForm>
      )}
    />
  );
}
