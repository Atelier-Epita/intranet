import { enc, http, request, type Signal } from './client';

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
export const createShortLink = (path: string, signal?: Signal) =>
  request<ShortLink>(BASE, { method: 'POST', body: { path }, signal });

/** Resolves a short link (404 when unknown or expired). */
export const getShortLink = (id: string, signal?: Signal) =>
  http.get<ShortLink>(`${BASE}/${enc(id)}`, signal);
