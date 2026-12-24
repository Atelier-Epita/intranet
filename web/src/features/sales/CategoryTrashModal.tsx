import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listCategories, restoreCategory } from '../../api/sales';
import type { Category } from '../../api/salesTypes';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { AppModal } from '../../components/overlay/AppModal';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { usePagedList } from '../../lib/usePagedList';
import { salesKeys } from './access';

/** Deleted categories, to restore. */
export function CategoryTrashModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const list = usePagedList(salesKeys.categories(), { deleted: true }, listCategories);
  const restore = (c: Category) =>
    dialog.ask({
      title: t('sales.categories.restoreConfirm', { name: c.name }),
      confirmLabel: t('sales.restore'),
      success: t('sales.restored'),
      run: async () => {
        await restoreCategory(c.id);
        await client.invalidateQueries({ queryKey: salesKeys.all });
      },
    });
  return (
    <AppModal onClose={onClose} title={t('sales.categories.trash')}>
      <DataTable<Category>
        {...list}
        label={t('sales.categories.trash')}
        getRowId={(c) => c.id}
        empty={<EmptyState compact title={t('sales.categories.trashEmpty')} />}
        columns={[
          {
            id: 'name',
            header: t('sales.categories.fields.name'),
            isRowHeader: true,
            cell: (c) => c.name,
          },
        ]}
        rowActions={(c) => [
          { id: 'restore', label: t('sales.restore'), onAction: () => restore(c) },
        ]}
      />
      {dialog.element}
    </AppModal>
  );
}
