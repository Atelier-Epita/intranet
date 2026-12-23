import { type QueryClient, queryOptions } from '@tanstack/react-query';
import { listMyDocuments } from '../../api/documents';
import type { DocumentToSign } from '../../api/documentTypes';
import type { Page } from '../../api/types';

export const documentKeys = {
  all: ['documents'] as const,
  mine: ['documents', 'mine'] as const,
  list: ['documents', 'list'] as const,
  detail: (id: string) => ['documents', 'detail', id] as const,
  session: (id: string) => ['documents', 'session', id] as const,
};

/** Every document of the signed-in member, loaded once per visit then kept up to date. */
export const myDocumentsQuery = queryOptions({
  queryKey: documentKeys.mine,
  queryFn: ({ signal }) => listMyDocuments({ limit: 100 }, signal),
  staleTime: Number.POSITIVE_INFINITY,
});

/** Replaces one document of that list after a signature step. */
export function storeMyDocument(client: QueryClient, doc: DocumentToSign) {
  client.setQueryData<Page<DocumentToSign>>(
    documentKeys.mine,
    (old) => old && { ...old, items: old.items.map((d) => (d.id === doc.id ? doc : d)) },
  );
}
