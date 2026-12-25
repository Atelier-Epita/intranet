import { createHash } from 'node:crypto';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { http, setServerHeaders } from '../api/client';
import { publicCache } from '../lib/pageCache';
import { jsonResponse } from '../test/render';
import { contentSecurityPolicy } from './csp';
import { forwardedFor } from './forwardedFor';
import { hashScripts, securePage } from './securePage';

const sha = (text: string) => createHash('sha256').update(text).digest('base64');

const PAGE =
  '<head><meta property="csp-nonce" content="N"/><link href="/a.css" nonce="N"/>' +
  '<script nonce="N">one()</script></head><body><script>injected()</script>' +
  '<script type="module" nonce="N" async="" src="/a.js"></script>' +
  '<script nonce="other">two()</script></body>';

const page = (init?: ResponseInit) =>
  new Response(PAGE, { headers: { 'Content-Type': 'text/html; charset=utf-8' }, ...init });

describe('hashScripts', () => {
  it('hashes only the inline scripts of the renderer and removes the nonce', () => {
    const { html, hashes } = hashScripts(PAGE, 'N');
    expect(hashes).toEqual([sha('one()')]);
    expect(html).not.toContain('nonce="N"');
    expect(html).not.toContain('csp-nonce');
    expect(html).toContain('<script>one()</script>');
  });
});

describe('securePage', () => {
  it('sends the hashes with the page', async () => {
    const res = await securePage(page(), 'N');
    const policy = res.headers.get('Content-Security-Policy');
    expect(policy).toContain(`script-src 'self' 'sha256-${sha('one()')}';`);
    expect(await res.text()).toContain('one()');
  });

  it('never lets a cache keep a server error', async () => {
    const headers = { 'Content-Type': 'text/html', 'Cache-Control': 'public, max-age=60' };
    const cache = async (status: number) =>
      (await securePage(page({ status, headers }), 'N')).headers.get('Cache-Control');
    expect(await cache(200)).toBe('public, max-age=60');
    expect(await cache(500)).toBe('no-store');
    expect(await cache(429)).toBe('no-store');
  });

  it('passes redirects through', async () => {
    const res = await securePage(
      new Response(null, { status: 307, headers: { Location: '/app' } }),
      'N',
    );
    expect(res.status).toBe(307);
    expect(res.headers.get('Location')).toBe('/app');
  });
});

describe('contentSecurityPolicy', () => {
  const directive = (name: string, env: Record<string, string>) =>
    contentSecurityPolicy([], env as NodeJS.ProcessEnv)
      .split('; ')
      .find((d) => d.startsWith(`${name} `));

  it('limits pictures and frames to the configured hosts', () => {
    const env = {
      PUBLIC_WEB_URL: 'https://intranet.test',
      S3_PUBLIC_ENDPOINT: 'https://s3.test/x',
      DOCUMENSO_PUBLIC_URL: 'https://sign.test/',
    };
    expect(directive('img-src', env)).toMatch(/ https:\/\/s3\.test$/);
    expect(directive('frame-src', env)).toBe("frame-src 'self' blob: https://sign.test");
    expect(directive('connect-src', env)).toContain('https://data.geopf.fr');
    expect(directive('object-src', env)).toBe("object-src 'none'");
  });

  it('accepts any HTTPS host there without configuration, never for scripts', () => {
    const env = { PUBLIC_WEB_URL: 'https://intranet.test', S3_PUBLIC_ENDPOINT: 'not a url' };
    expect(directive('img-src', env)).toMatch(/ https:$/);
    expect(directive('frame-src', env)).toBe("frame-src 'self' blob: https:");
    expect(directive('script-src', env)).toBe("script-src 'self'");
  });
});

describe('forwardedFor', () => {
  const request = (ip?: string, chain?: string) =>
    Object.assign(
      new Request('http://web.test/', { headers: chain ? { 'X-Forwarded-For': chain } : {} }),
      { ip },
    );

  it('appends the peer to the chain received', () => {
    expect(forwardedFor(request('::ffff:10.0.0.9', '1.2.3.4, 198.51.100.7'))).toBe(
      '1.2.3.4, 198.51.100.7, 10.0.0.9',
    );
    expect(forwardedFor(request('2001:db8::1'))).toBe('2001:db8::1');
  });

  it('sends nothing when the peer is unknown', () => {
    expect(forwardedFor(request(undefined, '1.2.3.4'))).toBeUndefined();
  });
});

describe('server headers', () => {
  afterEach(() => setServerHeaders(undefined));

  it('are added to API calls once registered', async () => {
    const fetchMock = vi.fn<typeof fetch>(async () => jsonResponse({}));
    vi.stubGlobal('fetch', fetchMock);
    setServerHeaders(() => ({ 'X-Forwarded-For': '192.0.2.1' }));
    await http.get('/v1/public/settings');
    expect(fetchMock.mock.calls[0]?.[1]?.headers).toMatchObject({ 'X-Forwarded-For': '192.0.2.1' });
  });
});

describe('publicCache', () => {
  it('keeps a page without its data out of caches', () => {
    expect(publicCache(true)['Cache-Control']).toMatch(/^public/);
    expect(publicCache(false)).toEqual({ 'Cache-Control': 'no-store' });
  });
});
