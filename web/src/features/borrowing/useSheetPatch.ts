import { useMutation, useQueryClient } from '@tanstack/react-query';
import { updateSheet } from '../../api/borrowing';
import type { Sheet, SheetPatch } from '../../api/borrowingTypes';
import { borrowingKeys } from './queries';

/**
 * Serialised draft updates: each change is computed from the latest cached sheet, so several
 * quick edits (scans, photos) never overwrite each other.
 */
export function useSheetPatch(sheet: Sheet) {
  const client = useQueryClient();
  const key = borrowingKeys.sheet(sheet.id);
  return useMutation({
    scope: { id: `sheet-${sheet.id}` },
    mutationFn: (change: (current: Sheet) => SheetPatch) =>
      updateSheet(sheet.id, change(client.getQueryData<Sheet>(key) ?? sheet)),
    onSuccess: (next) => client.setQueryData(key, next),
  });
}
