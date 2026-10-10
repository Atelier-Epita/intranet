import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createAddressCompletionClient } from './addressCompletion';

const address = {
  country: 'StreetAddress',
  fulltext: '14 bis Rue Voltaire, 75011 Paris',
  street: 'Rue Voltaire',
  zipcode: '75011',
  city: 'Paris',
};
const ok = (headers?: HeadersInit) =>
  Response.json({ status: 'OK', results: [address] }, { headers });
const tick = (ms = 0) => vi.advanceTimersByTimeAsync(ms);

beforeEach(() => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2026-10-10T12:00:00Z'));
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('anonymous address completion', () => {
  it('uses a direct anonymous GET, coalesces equal queries and preserves house numbers', async () => {
    const fetch = vi.fn(async () => ok());
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    const signal = new AbortController().signal;
    const first = complete(' 14 bis   rue Voltaire ', signal);
    const duplicate = complete('14 BIS RUE VOLTAIRE', signal);
    expect(await first).toEqual([
      { label: address.fulltext, line1: '14 bis Rue Voltaire', postalCode: '75011', city: 'Paris' },
    ]);
    expect(await duplicate).toEqual(await first);
    expect(fetch).toHaveBeenCalledTimes(1);
    const call = (fetch.mock.calls as unknown as [URL, RequestInit][])[0];
    if (!call) throw new Error('Missing request');
    const [url, options] = call;
    expect(url.origin).toBe('https://data.geopf.fr');
    expect(Object.fromEntries(url.searchParams)).toEqual({
      text: '14 bis rue Voltaire',
      type: 'StreetAddress',
      maximumResponses: '5',
    });
    expect(options).toMatchObject({ credentials: 'omit', referrerPolicy: 'no-referrer' });
    expect(options.headers).toBeUndefined();
    await complete('14 bis rue Voltaire', signal);
    expect(fetch).toHaveBeenCalledTimes(1);
    await tick(5 * 60_000 + 1);
    await complete('14 bis rue Voltaire', signal);
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('paces different fields through one queue and skips cancelled queued work', async () => {
    const fetch = vi.fn(async () => ok());
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    const cancel = new AbortController();
    const signal = new AbortController().signal;
    await complete('première rue', signal);
    const obsolete = complete('ancienne rue', cancel.signal);
    const latest = complete('nouvelle rue', signal);
    await tick(500);
    cancel.abort();
    await tick(499);
    expect(fetch).toHaveBeenCalledTimes(1);
    await tick(1);
    expect(await obsolete).toEqual([]);
    await latest;
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('filters by postal code and keeps each locality in a separate cache entry', async () => {
    const fetch = vi.fn(async (url: URL) => {
      const zipcode = url.searchParams.get('zipcode') ?? '75011';
      const city = zipcode === '69002' ? 'Lyon' : 'Paris';
      return Response.json({
        status: 'OK',
        results: [
          { ...address, zipcode, city, fulltext: `14 bis Rue Voltaire, ${zipcode} ${city}` },
        ],
      });
    });
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    const signal = new AbortController().signal;
    const paris = await complete('14 bis rue Voltaire', signal, {
      postalCode: ' 75011 ',
      city: 'Paris',
    });
    const pending = complete('14 bis rue Voltaire', signal, { postalCode: '69002', city: 'Paris' });
    await tick(1000);
    expect(await pending).toMatchObject([{ postalCode: '69002', city: 'Lyon' }]);
    const second = fetch.mock.calls[1]?.[0];
    expect(second?.searchParams.get('zipcode')).toBe('69002');
    expect(second?.searchParams.get('text')).toBe('14 bis rue Voltaire');
    expect(await complete('14 bis rue Voltaire', signal, { postalCode: '75011' })).toEqual(paris);
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('uses the city when postal codes are incomplete and refreshes when the city changes', async () => {
    const fetch = vi.fn(async (_url: URL) => ok());
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    const signal = new AbortController().signal;
    await complete('rue Voltaire', signal, { postalCode: '75', city: '  Saint   Louis ' });
    const first = fetch.mock.calls[0]?.[0];
    expect(first?.searchParams.get('text')).toBe('rue Voltaire Saint Louis');
    expect(first?.searchParams.has('zipcode')).toBe(false);
    await complete('RUE VOLTAIRE', signal, { postalCode: 'invalid', city: 'saint louis' });
    expect(fetch).toHaveBeenCalledTimes(1);
    const other = complete('rue Voltaire', signal, { city: 'Lyon' });
    await tick(1000);
    await other;
    expect(fetch.mock.calls[1]?.[0].searchParams.get('text')).toBe('rue Voltaire Lyon');
    await complete('ab', signal, { postalCode: '75011', city: 'Paris' });
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('applies an exhausted success quota before another field searches', async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(ok({ 'RateLimit-Remaining': '0', 'RateLimit-Reset': '3' }))
      .mockImplementation(async () => ok());
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    const signal = new AbortController().signal;
    await complete('première rue', signal);
    const next = complete('nouvelle rue', signal);
    await tick(3099);
    expect(fetch).toHaveBeenCalledTimes(1);
    await tick(1);
    await next;
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('shares Retry-After cooldown even when the rate-limited query is replaced', async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(
        new Response('Too many requests', { status: 429, headers: { 'Retry-After': '7' } }),
      )
      .mockImplementation(async () => ok());
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    const cancel = new AbortController();
    const obsolete = complete('ancienne rue', cancel.signal);
    await tick();
    cancel.abort();
    const latest = complete('nouvelle rue', new AbortController().signal);
    await tick(7099);
    expect(fetch).toHaveBeenCalledTimes(1);
    await tick(1);
    expect(await obsolete).toEqual([]);
    expect(await latest).toHaveLength(1);
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('waits at least five seconds after a headerless 429, then recovers silently', async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(new Response('<html>429</html>', { status: 429 }))
      .mockImplementation(async () => ok());
    vi.stubGlobal('fetch', fetch);
    const pending = createAddressCompletionClient()('rue Voltaire', new AbortController().signal);
    await tick(5099);
    expect(fetch).toHaveBeenCalledTimes(1);
    await tick(1);
    expect(await pending).toHaveLength(1);
  });

  it('backs off network and malformed payload failures without caching them as empty results', async () => {
    const fetch = vi
      .fn()
      .mockRejectedValueOnce(new TypeError('offline'))
      .mockResolvedValueOnce(Response.json({ status: 'ERROR', results: [] }))
      .mockImplementation(async () => ok());
    vi.stubGlobal('fetch', fetch);
    const pending = createAddressCompletionClient()('rue Voltaire', new AbortController().signal);
    await tick(1999);
    expect(fetch).toHaveBeenCalledTimes(1);
    await tick(1);
    expect(fetch).toHaveBeenCalledTimes(2);
    await tick(3999);
    expect(fetch).toHaveBeenCalledTimes(2);
    await tick(1);
    expect(await pending).toHaveLength(1);
  });

  it('times out slow requests and stops retrying when the field is cancelled', async () => {
    const fetch = vi.fn(
      (_url: URL, options: RequestInit) =>
        new Promise((_resolve, reject) =>
          options.signal?.addEventListener('abort', () =>
            reject(new DOMException('Aborted', 'AbortError')),
          ),
        ),
    );
    vi.stubGlobal('fetch', fetch);
    const controller = new AbortController();
    const pending = createAddressCompletionClient()('rue Voltaire', controller.signal);
    await tick(5000);
    expect(fetch.mock.calls[0]?.[1].signal?.aborted).toBe(true);
    controller.abort();
    await tick(60_000);
    expect(await pending).toEqual([]);
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it('does not contact IGN for short values, cancelled work or SSR', async () => {
    const fetch = vi.fn();
    vi.stubGlobal('fetch', fetch);
    const complete = createAddressCompletionClient();
    await complete('ab', new AbortController().signal);
    await complete('rue Voltaire', AbortSignal.abort());
    vi.stubGlobal('window', undefined);
    await complete('rue Voltaire', new AbortController().signal);
    expect(fetch).not.toHaveBeenCalled();
  });
});
