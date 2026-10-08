import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { deleteItem, restoreItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { inventoryKeys } from './queries';

/**
 * Delete (soft), force delete (admin mode, typed confirmation) and restore of an item, each
 * behind a confirmation with a toast as feedback. Resolves true when the action succeeded.
 */
export function useItemLifecycle() {
  const { t } = useTranslation();
  const confirm = useConfirm();
  const client = useQueryClient();
  const problem = useProblemMessage();

  function saved(item: Item, next: Item | undefined) {
    if (next) client.setQueryData(inventoryKeys.item(item.id), next);
    else client.removeQueries({ queryKey: inventoryKeys.item(item.id) });
    void client.invalidateQueries({ queryKey: inventoryKeys.lists() });
  }

  async function run(action: () => Promise<Item | undefined>, item: Item, done: string) {
    try {
      saved(item, await action());
      toast.success(done);
      return true;
    } catch (err) {
      toast.error(problem(err));
      return false;
    }
  }

  return {
    remove: async (item: Item) =>
      (await confirm({
        title: t('inventory.deleteTitle', { name: item.name }),
        description: t('inventory.deleteConfirm'),
        confirmLabel: t('common.delete'),
        destructive: true,
      })) && run(() => deleteItem(item.id), item, t('inventory.deleted_toast')),
    forceRemove: async (item: Item) =>
      (await confirm({
        title: t('inventory.forceDelete'),
        description: t('inventory.forceDeleteConfirm'),
        confirmLabel: t('inventory.forceDelete'),
        destructive: true,
        typeToConfirm: item.short_code,
      })) && run(() => deleteItem(item.id, true), item, t('inventory.purged')),
    restore: (item: Item) => run(() => restoreItem(item.id), item, t('inventory.restored')),
  };
}
