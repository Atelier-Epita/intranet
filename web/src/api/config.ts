const DEFAULT_API_URL = 'http://localhost:8080';

function trimSlash(url: string): string {
  return url.endsWith('/') ? url.slice(0, -1) : url;
}

/**
 * Returns the API base URL. The SSR server may use `API_INTERNAL_URL` to reach the
 * gateway on a private network; the browser always uses `VITE_API_URL`.
 */
export function apiBaseUrl(): string {
  const isServer = typeof window === 'undefined';
  const env = typeof process === 'undefined' ? undefined : process.env;
  const url =
    (isServer ? env?.API_INTERNAL_URL || env?.VITE_API_URL : undefined) ||
    import.meta.env.VITE_API_URL ||
    DEFAULT_API_URL;
  return trimSlash(url);
}

/** Browser-facing API base URL (never the internal SSR one), e.g. for links shown to users. */
export function publicApiUrl(): string {
  const env = typeof process === 'undefined' ? undefined : process.env;
  const server = typeof window === 'undefined' ? env?.VITE_API_URL : undefined;
  return trimSlash(server || import.meta.env.VITE_API_URL || DEFAULT_API_URL);
}
