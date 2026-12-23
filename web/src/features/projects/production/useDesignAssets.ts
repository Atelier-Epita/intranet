import { useQueries } from '@tanstack/react-query';
import { listAssets } from '../../../api/sales';
import { useSession } from '../../../app/SessionContext';
import { Permissions } from '../../../lib/permissions';
import type { DesignAsset } from './designForm';

/** An asset with the file holding it. */
export interface DesignFile extends DesignAsset {
  file_id: string;
}

/** Files of the sold products, which are the designs a project can use. */
export function useDesignAssets(products: readonly (string | undefined)[], enabled = true) {
  const { can } = useSession();
  const ids = [...new Set(products.filter((id): id is string => Boolean(id)))];
  const results = useQueries({
    queries: ids.map((id) => ({
      queryKey: ['sales', 'assets', 'of', id],
      queryFn: ({ signal }: { signal: AbortSignal }) => listAssets(id, { limit: 100 }, signal),
      enabled: enabled && can(Permissions.salesAssetRead),
    })),
  });
  return results.flatMap((r) =>
    (r.data?.items ?? []).map((a): DesignFile => ({ id: a.id, name: a.name, file_id: a.file_id })),
  );
}
