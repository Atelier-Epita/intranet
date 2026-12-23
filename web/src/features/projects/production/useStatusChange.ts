import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useCallback, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../../api/client';
import { setItemsStatus, updateItem } from '../../../api/projectProduction';
import type { ItemStatus, ItemStatusInput } from '../../../api/projectProductionTypes';
import { useProblemMessage } from '../../../app/ProblemAlert';
import { toast } from '../../../components/toast';
import { chunk, MAX_STATUS_ITEMS } from './items';
import { refreshProduction } from './queries';

/** The items made before the projects held the production are still being copied. */
export const isImporting = (error: unknown) =>
  error instanceof ApiError && error.code === 'production_importing';

export interface StatusChange {
  project: string;
  input: ItemStatusInput;
}

export interface StatusActions {
  /** Status asked for an item, until the server answered and the screen is up to date. */
  pending: ReadonlyMap<string, ItemStatus>;
  /** Resolves to false when refused: the reason was shown. */
  setStatus: (change: StatusChange) => Promise<boolean>;
  isSaving: boolean;
  /** A change was refused because the old items are still being copied. */
  importing: boolean;
}

/** Changes statuses, showing them at once and telling what went wrong. */
export function useStatusChange(): StatusActions {
  const { t } = useTranslation();
  const client = useQueryClient();
  const problem = useProblemMessage();
  const [pending, setPending] = useState<ReadonlyMap<string, ItemStatus>>(new Map());
  const [importing, setImporting] = useState(false);
  const { mutateAsync, isPending } = useMutation({
    mutationFn: async ({ project, input }: StatusChange) => {
      if (!input.item_ids) return setItemsStatus(project, input);
      const [first, ...others] = input.item_ids;
      if (first && others.length === 0) {
        // Allowed to who may work on items without reading their project (scanned labels).
        const { item_ids: _, line_id: __, ...patch } = input;
        await updateItem(first, patch);
        return 1;
      }
      let changed = 0;
      for (const item_ids of chunk(input.item_ids, MAX_STATUS_ITEMS)) {
        changed += await setItemsStatus(project, { ...input, item_ids });
      }
      return changed;
    },
    onMutate: ({ input }) =>
      setPending(
        (map) => new Map([...map, ...ids(input).map((id) => [id, input.status] as const)]),
      ),
    onSuccess: async (changed, { project }) => {
      setImporting(false);
      if (changed === 0) toast.info(t('projects.production.unchanged'));
      else if (changed > 1) toast.success(t('projects.production.changed', { count: changed }));
      await refreshProduction(client, project);
    },
    onError: (error, { project }) => {
      if (isImporting(error)) setImporting(true);
      else toast.error(problem(error));
      void refreshProduction(client, project);
    },
    onSettled: (_data, _error, { input }) =>
      setPending((map) => {
        const next = new Map(map);
        for (const id of ids(input)) next.delete(id);
        return next;
      }),
  });
  const setStatus = useCallback(
    (change: StatusChange) =>
      mutateAsync(change).then(
        () => true,
        () => false,
      ),
    [mutateAsync],
  );
  return useMemo(
    () => ({ pending, setStatus, isSaving: isPending, importing }),
    [pending, setStatus, isPending, importing],
  );
}

const ids = (input: ItemStatusInput) => input.item_ids ?? [];
