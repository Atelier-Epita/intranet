import { enc, http, listPage, request, type Signal } from './client';
import type { PageParams } from './types';

const BASE = '/v1/files';

/** Stored file metadata (`services/files/openapi.yaml`). */
export interface StoredFile {
  id: string;
  owner: string;
  site_id: string;
  name: string;
  content_type: string;
  size: number;
  variants: { name: 'original' | 'thumb'; content_type: string; size: number }[];
  purpose?: string;
  uploaded_by: string;
  created_at: string;
}

export interface FileUrl {
  url: string;
  variant: 'original' | 'thumb';
  expires_at: string;
}

export interface UploadOptions {
  /** Owner resource ARN, e.g. `atl:inventory:paris:item/01J…`. */
  owner: string;
  /** Extra authz parents (project of the owner site). */
  parents?: string[];
  purpose?: string;
}

/** Uploads a file attached to an owner resource (images are converted to webp server-side). */
export function uploadFile(
  file: Blob,
  options: UploadOptions,
  name = 'photo',
): Promise<StoredFile> {
  const body = new FormData();
  body.append('file', file, file instanceof File ? file.name : name);
  body.append('owner', options.owner);
  for (const parent of options.parents ?? []) body.append('parents', parent);
  if (options.purpose) body.append('purpose', options.purpose);
  return request(BASE, { method: 'POST', body });
}

export const listFiles = (owner: string, page: PageParams = {}, signal?: Signal) =>
  listPage<StoredFile>(BASE, { owner, ...page }, signal);

export const deleteFile = (id: string) => http.delete(`${BASE}/${enc(id)}`);

/** Short-lived presigned download URL of a file variant. */
export const fileUrl = (id: string, variant: 'original' | 'thumb' = 'original', signal?: Signal) =>
  request<FileUrl>(`${BASE}/${enc(id)}/url`, { query: { variant }, signal });
