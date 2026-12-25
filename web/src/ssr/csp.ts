import { addressCompletionUrl, publicApiUrl } from '../api/config';

/** Discord account pictures and server icons (administration and profile pages). */
const DISCORD_CDN = 'https://cdn.discordapp.com';

/** Origin of an http(s) URL; undefined for anything else. */
function originOf(url: string | undefined): string | undefined {
  if (!url) return undefined;
  try {
    const { protocol, origin } = new URL(url);
    return protocol === 'https:' || protocol === 'http:' ? origin : undefined;
  } catch {
    return undefined;
  }
}

/**
 * Policy of a page whose inline scripts have the given hashes. Hosts come from the environment:
 * `S3_PUBLIC_ENDPOINT` (pictures) and `DOCUMENSO_PUBLIC_URL` (signing frame). Without them any
 * HTTPS host is accepted there (HTTP too on a site without TLS); scripts are never relaxed.
 */
export function contentSecurityPolicy(scriptHashes: readonly string[], env = process.env): string {
  const anyHost = env.PUBLIC_WEB_URL?.startsWith('https://') ? 'https:' : 'https: http:';
  const api = originOf(publicApiUrl()) ?? '';
  const directives: Record<string, string[]> = {
    'default-src': ["'self'"],
    'script-src': ["'self'", ...scriptHashes.map((hash) => `'sha256-${hash}'`)],
    // React and React Aria write style attributes and elements.
    'style-src': ["'self'", "'unsafe-inline'"],
    'img-src': [
      "'self'",
      'data:',
      'blob:',
      api,
      DISCORD_CDN,
      originOf(env.S3_PUBLIC_ENDPOINT) ?? anyHost,
    ],
    'font-src': ["'self'", 'data:'],
    'connect-src': ["'self'", api, originOf(addressCompletionUrl()) ?? ''],
    // blob: PDF previews.
    'frame-src': ["'self'", 'blob:', originOf(env.DOCUMENSO_PUBLIC_URL) ?? anyHost],
    'object-src': ["'none'"],
    'base-uri': ["'none'"],
    'form-action': ["'self'"],
    // 'self': the embedded signing page may redirect back to the intranet inside its frame.
    'frame-ancestors': ["'self'"],
  };
  return Object.entries(directives)
    .map(([name, sources]) => [name, ...new Set(sources.filter(Boolean))].join(' '))
    .join('; ');
}
