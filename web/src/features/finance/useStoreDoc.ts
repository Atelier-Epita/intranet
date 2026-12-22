import { useQueryClient } from '@tanstack/react-query';
import { financeKeys } from './queries';

/** Caches a document returned by the API and refreshes the lists of its kind. */
export function useStoreDoc(kind: string) {
  const client = useQueryClient();
  return (doc: { id: string }) => {
    client.setQueryData(financeKeys.detail(kind, doc.id), doc);
    return client.invalidateQueries({ queryKey: financeKeys.list(kind) });
  };
}
