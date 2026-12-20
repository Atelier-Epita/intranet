import { isAdminMode } from './adminMode';
import { apiBaseUrl } from './config';
import type { PageParams, Problem } from './types';

/** Error thrown for any non-2xx response or network failure. */
export class ApiError extends Error {
  readonly problem: Problem;

  constructor(problem: Problem) {
    super(problem.detail ?? problem.title);
    this.name = 'ApiError';
    this.problem = problem;
  }

  get status(): number {
    return this.problem.status;
  }

  get code(): string | undefined {
    return this.problem.code;
  }
}

export type QueryValue = string | number | boolean | undefined | null;

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  query?: Record<string, QueryValue>;
  body?: unknown;
  signal?: AbortSignal;
  /** Fetch cache mode, e.g. `no-store` for sensitive documents. */
  cache?: RequestCache;
}

/** Builds an absolute API URL, skipping empty query values. */
export function buildUrl(path: string, query?: Record<string, QueryValue>): string {
  const url = new URL(apiBaseUrl() + path);
  for (const [key, value] of Object.entries(query ?? {})) {
    if (value !== undefined && value !== null && value !== '') {
      url.searchParams.set(key, String(value));
    }
  }
  return url.toString();
}

/** Converts pagination parameters to query values. */
export function pageQuery(params: PageParams = {}): Record<string, QueryValue> {
  return { limit: params.limit, cursor: params.cursor };
}

let onUnauthorized: ((path: string) => void) | undefined;

/** Registers the callback run when the API answers 401 (the session ended); `undefined` removes it. */
export function setUnauthorizedHandler(handler: ((path: string) => void) | undefined): void {
  onUnauthorized = handler;
}

async function toProblem(res: Response): Promise<Problem> {
  const fallback: Problem = {
    type: 'about:blank',
    title: res.statusText || 'Error',
    status: res.status,
  };
  try {
    const body = (await res.json()) as Partial<Problem>;
    return { ...fallback, ...body, status: body.status ?? res.status };
  } catch {
    return fallback;
  }
}

function encodeBody(body: unknown, headers: Record<string, string>): BodyInit | undefined {
  if (body === undefined) return undefined;
  // Multipart: the browser sets the boundary itself.
  if (body instanceof FormData) return body;
  headers['Content-Type'] = 'application/json';
  return JSON.stringify(body);
}

async function send(path: string, options: RequestOptions, accept: string): Promise<Response> {
  const headers: Record<string, string> = { Accept: accept };
  const body = encodeBody(options.body, headers);
  if (isAdminMode()) headers['X-Atl-Admin-Mode'] = '1';

  let res: Response;
  try {
    res = await fetch(buildUrl(path, options.query), {
      method: options.method ?? 'GET',
      headers,
      credentials: 'include',
      body,
      signal: options.signal,
      ...(options.cache ? { cache: options.cache } : {}),
    });
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err;
    throw new ApiError({
      type: 'about:blank',
      title: 'Network error',
      status: 0,
      code: 'network_error',
      detail: err instanceof Error ? err.message : String(err),
    });
  }

  if (!res.ok) {
    if (res.status === 401) onUnauthorized?.(path);
    throw new ApiError(await toProblem(res));
  }
  return res;
}

/**
 * Sends a request to the API. The session cookie is always included and the admin
 * mode header is added when admin mode is enabled. A `FormData` body is sent as multipart.
 */
export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const res = await send(path, options, 'application/json, application/problem+json');
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

/** A downloaded file. */
export interface Download {
  blob: Blob;
  filename: string;
}

function filenameOf(res: Response, fallback: string): string {
  const header = res.headers.get('Content-Disposition') ?? '';
  const match = /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(header);
  return match?.[1] ? decodeURIComponent(match[1]) : fallback;
}

/** Fetches a file (CSV, JSON export, …) with the same session and error handling as `request`. */
export async function download(
  path: string,
  fallbackName: string,
  options: RequestOptions = {},
): Promise<Download> {
  const res = await send(path, options, '*/*');
  return { blob: await res.blob(), filename: filenameOf(res, fallbackName) };
}

/** True when the error is an aborted request (superseded or cancelled). */
export function isAbortError(err: unknown): boolean {
  return err instanceof DOMException && err.name === 'AbortError';
}
