const DEFAULT_API_URL = 'http://localhost:8080';

declare global {
  interface Window {
    /** Public API URL handed over at runtime by the SSR shell (see `runtimeConfigScript`). */
    __ATELIER_API_URL__?: string;
  }
}

function trimSlash(url: string): string {
  return url.endsWith('/') ? url.slice(0, -1) : url;
}

function serverEnv(): NodeJS.ProcessEnv | undefined {
  return typeof window === 'undefined' && typeof process !== 'undefined' ? process.env : undefined;
}

/**
 * Browser-facing API base URL (never the internal SSR one), e.g. for links shown to users.
 * The SSR server reads `VITE_API_URL` at runtime and hands it to the browser through the page, so one
 * image serves any host; the build-time `VITE_API_URL` is only a fallback.
 */
export function publicApiUrl(): string {
  const runtime =
    typeof window === 'undefined' ? serverEnv()?.VITE_API_URL : window.__ATELIER_API_URL__;
  return trimSlash(runtime || import.meta.env.VITE_API_URL || DEFAULT_API_URL);
}

/**
 * Returns the API base URL. The SSR server may use `API_INTERNAL_URL` to reach the
 * gateway on a private network; the browser always uses the public one.
 */
export function apiBaseUrl(): string {
  const internal = serverEnv()?.API_INTERNAL_URL;
  return internal ? trimSlash(internal) : publicApiUrl();
}

/** Inline script handing the public API URL to the browser; rendered by the SSR shell, `<` escaped. */
export function runtimeConfigScript(): string {
  return `window.__ATELIER_API_URL__=${JSON.stringify(publicApiUrl()).replaceAll('<', '\\u003c')};`;
}
