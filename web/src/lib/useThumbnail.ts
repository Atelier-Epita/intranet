import { useQuery } from '@tanstack/react-query';
import { fileUrl } from '../api/files';

/** Short-lived presigned URL of the thumbnail of a stored image; idle without a file. */
export function useThumbnail(fileId: string) {
  return useQuery({
    queryKey: ['files', 'url', fileId, 'thumb'],
    queryFn: ({ signal }) => fileUrl(fileId, 'thumb', signal),
    staleTime: 60_000,
    enabled: fileId !== '',
  });
}
