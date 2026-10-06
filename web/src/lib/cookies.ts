export const LANGS = ['fr', 'en'] as const;
export type Lang = (typeof LANGS)[number];
export type Theme = 'light' | 'dark';

export interface Prefs {
  lang: Lang;
  theme: Theme;
}

const YEAR_S = 31_536_000;

/** Parses raw cookie values into preferences, falling back to French / light. */
export function parsePrefs(lang?: string, theme?: string): Prefs {
  return {
    lang: (LANGS as readonly string[]).includes(lang ?? '') ? (lang as Lang) : 'fr',
    theme: theme === 'dark' ? 'dark' : 'light',
  };
}

/** Reads a cookie from `document.cookie`. */
export function readDocumentCookie(name: string): string | undefined {
  if (typeof document === 'undefined') return undefined;
  const match = document.cookie.split('; ').find((c) => c.startsWith(`${name}=`));
  return match ? decodeURIComponent(match.slice(name.length + 1)) : undefined;
}

/** Persists a preference cookie readable by the SSR server. */
export function writePrefCookie(name: 'lang' | 'theme', value: string): void {
  // biome-ignore lint/suspicious/noDocumentCookie: plain preference cookie, no Cookie Store API in Firefox.
  document.cookie = `${name}=${encodeURIComponent(value)}; Path=/; Max-Age=${YEAR_S}; SameSite=Lax`;
}
