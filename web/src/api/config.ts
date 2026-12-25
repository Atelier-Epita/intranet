const DEFAULT_API_URL = 'http://localhost:8080';
const DEFAULT_ADDRESS_URL = 'https://data.geopf.fr/geocodage/completion/';

declare global {
  interface Window {
    /** Public API URL handed over at runtime by the SSR shell (see `runtimeConfigScript`). */
    __ATELIER_API_URL__?: string;
    /** Public site URL handed over by the SSR shell (link previews). */
    __ATELIER_WEB_URL__?: string;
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

/**
 * Public site base URL (`PUBLIC_WEB_URL`, read at runtime by the SSR server and handed to the
 * browser) for absolute links in link previews; empty when not configured.
 */
export function publicWebUrl(): string {
  const runtime =
    typeof window === 'undefined' ? serverEnv()?.PUBLIC_WEB_URL : window.__ATELIER_WEB_URL__;
  return trimSlash(runtime ?? '');
}

/** Address completion API called by the browser (IGN Géoplateforme), chosen at build time. */
export function addressCompletionUrl(): string {
  return import.meta.env.VITE_ADDRESS_COMPLETION_URL || DEFAULT_ADDRESS_URL;
}

const literal = (value: string) => JSON.stringify(value).replaceAll('<', '\\u003c');

/** Inline script handing the public URLs to the browser; rendered by the SSR shell, `<` escaped. */
export function runtimeConfigScript(): string {
  const api = `window.__ATELIER_API_URL__=${literal(publicApiUrl())};`;
  const web = publicWebUrl();
  return web ? `${api}window.__ATELIER_WEB_URL__=${literal(web)};` : api;
}
