import type { ParseKeys } from 'i18next';
import { useTranslation } from 'react-i18next';
import type { RowAction } from '../../components/data-table/DataTable';
import type { useActionDialog } from '../finance/useActionDialog';

interface Named {
  id: string;
  name: string;
  deleted_at?: string;
}

interface Options {
  dialog: ReturnType<typeof useActionDialog>;
  /** Translation keys of the confirmations (`{{name}}` is the row name). */
  keys: { restoreConfirm: ParseKeys; deleteConfirm: ParseKeys; trashHint: ParseKeys };
  open: (id: string) => void;
  remove: (id: string) => Promise<unknown>;
  restore: (id: string) => Promise<unknown>;
  refresh: () => Promise<unknown>;
  canUpdate: boolean;
  canDelete: boolean;
  /** Read-only users can still open the row (details) instead of getting no action. */
  viewable?: boolean;
}

/**
 * Row actions of a soft-deletable resource: open or edit, move to the trash, restore from it.
 * Each destructive action asks for confirmation and refreshes the list.
 */
export function useTrashActions<T extends Named>(o: Options) {
  const { t } = useTranslation();
  const confirm = (
    run: () => Promise<unknown>,
    ask: {
      title: string;
      description?: string;
      label: string;
      success: string;
      destructive?: boolean;
    },
  ) =>
    o.dialog.ask({
      title: ask.title,
      description: ask.description,
      confirmLabel: ask.label,
      destructive: ask.destructive,
      success: ask.success,
      run: async () => {
        await run();
        await o.refresh();
      },
    });

  return (row: T): RowAction[] => {
    if (row.deleted_at) {
      return o.canDelete
        ? [
            {
              id: 'restore',
              label: t('sales.restore'),
              onAction: () =>
                confirm(() => o.restore(row.id), {
                  title: t(o.keys.restoreConfirm, { name: row.name }),
                  label: t('sales.restore'),
                  success: t('sales.restored'),
                }),
            },
          ]
        : [];
    }
    const view = o.canUpdate || o.viewable;
    return [
      ...(view
        ? [
            {
              id: 'open',
              label: o.canUpdate ? t('common.edit') : t('sales.open'),
              onAction: () => o.open(row.id),
            },
          ]
        : []),
      ...(o.canDelete
        ? [
            {
              id: 'delete',
              label: t('common.delete'),
              destructive: true,
              onAction: () =>
                confirm(() => o.remove(row.id), {
                  title: t(o.keys.deleteConfirm, { name: row.name }),
                  description: t(o.keys.trashHint),
                  label: t('common.delete'),
                  success: t('sales.deleted'),
                  destructive: true,
                }),
            },
          ]
        : []),
    ];
  };
}
