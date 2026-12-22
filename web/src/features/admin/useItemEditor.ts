import { type QueryKey, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { RowAction } from '../../components/data-table/DataTable';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { useItemModal } from './overlays';

export interface ItemEditorOptions<T> {
  /** Name of the form modal in the URL. */
  name: string;
  rows: readonly T[] | undefined;
  remove: (id: string) => Promise<unknown>;
  /** List refreshed after a deletion. */
  queryKey: QueryKey;
  /** Texts of a deletion: dialog title and description, then the toast. */
  texts: (row: T) => { title: string; description: string; deleted: string };
}

/** Create, edit and delete of the items of an administration list, one form modal at a time. */
export function useItemEditor<T extends { id: string }>(options: ItemEditorOptions<T>) {
  const { name, rows, remove, queryKey, texts } = options;
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const modal = useItemModal(name);
  const removal = useMutation({
    mutationFn: (row: T) => remove(row.id),
    onSuccess: (_, row) => {
      toast.success(texts(row).deleted);
      return client.invalidateQueries({ queryKey });
    },
  });
  const edit = (row: T) => modal.open({ item: row.id });
  const item = rows?.find((row) => row.id === modal.id);

  return {
    add: () => modal.open({ item: 'new' }),
    edit,
    rowActions: (row: T): RowAction[] => [
      { id: 'edit', label: t('common.edit'), onAction: () => edit(row) },
      {
        id: 'delete',
        label: t('common.delete'),
        destructive: true,
        onAction: async () => {
          const { title, description } = texts(row);
          if (await confirmDelete(title, description)) removal.mutate(row);
        },
      },
    ],
    removeError: removal.error,
    /** Open form: `item` is undefined for a creation. */
    form: modal.id === 'new' || item ? { key: modal.id, item, onClose: modal.close } : undefined,
  };
}
