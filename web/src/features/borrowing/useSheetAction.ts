import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { cancelSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { borrowingKeys } from './queries';

/** Mutation returning the next state of a sheet, stored in its cache; the lists are refreshed. */
export function useSheetAction(
  sheet: Sheet,
  mutationFn: () => Promise<Sheet>,
  onDone?: (next: Sheet) => void,
) {
  const client = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: (next) => {
      onDone?.(next);
      client.setQueryData(borrowingKeys.sheet(sheet.id), next);
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
    },
  });
}

/** Cancellation of a sheet; `ask` runs it once confirmed. */
export function useCancelSheet(sheet: Sheet, onDone?: () => void) {
  const { t } = useTranslation();
  const confirmDelete = useConfirmDelete();
  const cancel = useSheetAction(sheet, () => cancelSheet(sheet.id), onDone);
  const label = t('borrowing.cancel');
  const ask = async () => {
    if (await confirmDelete(label, t('borrowing.cancelConfirm'), label)) cancel.mutate();
  };
  return { ...cancel, ask };
}
