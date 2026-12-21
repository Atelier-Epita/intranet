import { request } from './client';

/** A short share link (`<web>/s/<id>`) to an intranet path. */
export interface ShortLink {
  id: string;
  path: string;
  /** Shareable address. */
  url: string;
  created_at: string;
  expires_at: string;
}

const BASE = '/v1/shortlinks';

/** Shortens an intranet path; sharing the same path again returns the same link. */
export function createShortLink(path: string, signal?: AbortSignal): Promise<ShortLink> {
  return request(BASE, { method: 'POST', body: { path }, signal });
}

/** Resolves a short link (404 when unknown or expired). */
export function getShortLink(id: string, signal?: AbortSignal): Promise<ShortLink> {
  return request(`${BASE}/${encodeURIComponent(id)}`, { signal });
}
