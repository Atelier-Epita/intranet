import { createHash } from 'node:crypto';
import { contentSecurityPolicy } from './csp';

const SCRIPT = /<script\b([^>]*)>([\s\S]*?)<\/script/gi;

/**
 * Hashes the inline scripts written by the renderer, recognised by the nonce of the render, and
 * removes that nonce. The page and its policy can then be cached together, and a script injected
 * in the page gets no hash.
 */
export function hashScripts(html: string, nonce: string): { html: string; hashes: string[] } {
  const mark = ` nonce="${nonce}"`;
  const hashes = new Set<string>();
  for (const [, attrs = '', body = ''] of html.matchAll(SCRIPT)) {
    if (attrs.includes(mark) && !/\ssrc=/.test(attrs)) {
      hashes.add(createHash('sha256').update(body).digest('base64'));
    }
  }
  const clean = html.replace(/<meta\b[^>]*\bproperty="csp-nonce"[^>]*>/, '').replaceAll(mark, '');
  return { html: clean, hashes: [...hashes] };
}

/** Adds the content security policy to a rendered page; server errors are never cached. */
export async function securePage(res: Response, nonce: string): Promise<Response> {
  const headers = new Headers(res.headers);
  if (res.status >= 500 || res.status === 429) headers.set('Cache-Control', 'no-store');
  if (!res.body || !headers.get('Content-Type')?.startsWith('text/html')) {
    return new Response(res.body, { status: res.status, headers });
  }
  // The hashes go in the headers, so the page is complete before it is sent.
  const { html, hashes } = hashScripts(await res.text(), nonce);
  headers.set('Content-Security-Policy', contentSecurityPolicy(hashes));
  headers.delete('Content-Length');
  return new Response(html, { status: res.status, headers });
}
