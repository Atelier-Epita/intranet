import { pageQuery, request } from './client';
import type { Page, PageParams } from './types';

const BASE = '/v1/files';
const enc = encodeURIComponent;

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

export function listFiles(owner: string, page: PageParams = {}, signal?: AbortSignal) {
  return request<Page<StoredFile>>(BASE, { query: { owner, ...pageQuery(page) }, signal });
}

export function deleteFile(id: string): Promise<void> {
  return request(`${BASE}/${enc(id)}`, { method: 'DELETE' });
}

/** Short-lived presigned download URL of a file variant. */
export function fileUrl(
  id: string,
  variant: 'original' | 'thumb' = 'original',
  signal?: AbortSignal,
): Promise<FileUrl> {
  return request(`${BASE}/${enc(id)}/url`, { query: { variant }, signal });
}
