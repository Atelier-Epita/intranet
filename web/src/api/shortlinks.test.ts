import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { jsonResponse } from '../test/render';
import { createShortLink, getShortLink } from './shortlinks';

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  fetchMock.mockImplementation(async () => jsonResponse({ id: 'aZ3_k9' }));
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

function lastCall(): { url: URL; init: RequestInit } {
  const [url, init] = fetchMock.mock.calls.at(-1) ?? [];
  return { url: new URL(String(url)), init: init ?? {} };
}

describe('shortlinks endpoints', () => {
  it('creates a link for a path', async () => {
    await createShortLink('/app/search?q=dupont');
    const { url, init } = lastCall();
    expect(url.pathname).toBe('/v1/shortlinks');
    expect(init.method).toBe('POST');
    expect(init.body).toBe('{"path":"/app/search?q=dupont"}');
  });

  it('resolves a link by id', async () => {
    await getShortLink('aZ3_-9');
    expect(lastCall().url.pathname).toBe('/v1/shortlinks/aZ3_-9');
  });
});
