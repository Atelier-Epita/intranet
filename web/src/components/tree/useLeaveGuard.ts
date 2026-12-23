import { useBlocker } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { useConfirm } from '../overlay/ConfirmDialog';

/**
 * Asks for a confirmation before leaving the page while `dirty`. Opening a modal on the same page
 * asks nothing; `searchKeys` lists the search parameters that replace the content (views, tabs).
 */
export function useLeaveGuard(dirty: boolean, searchKeys: readonly string[] = []) {
  const { t } = useTranslation();
  const confirm = useConfirm();
  useBlocker({
    disabled: !dirty,
    enableBeforeUnload: () => dirty,
    shouldBlockFn: async ({ current, next }) => {
      const was = current.search as Record<string, unknown>;
      const will = next.search as Record<string, unknown>;
      const leaves =
        current.pathname !== next.pathname || searchKeys.some((key) => was[key] !== will[key]);
      if (!leaves) return false;
      return !(await confirm({
        title: t('ui.tree.leaveTitle'),
        description: t('ui.tree.leaveBody'),
        confirmLabel: t('ui.tree.leave'),
        destructive: true,
      }));
    },
  });
}
