import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { jsonResponse } from '../test/render';
import { devLogin, getAuthConfig, getMe, loginUrl, logout } from './auth';
import { getPublicSettings, listPublicEvents } from './public';
import { search } from './search';

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  fetchMock.mockImplementation(async () => jsonResponse({ items: [] }));
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

function lastCall(): { url: URL; init: RequestInit } {
  const [url, init] = fetchMock.mock.calls.at(-1) ?? [];
  return { url: new URL(String(url)), init: init ?? {} };
}

describe('endpoints', () => {
  it('public settings', async () => {
    await getPublicSettings();
    expect(lastCall().url.pathname).toBe('/v1/public/settings');
  });

  it('public events with range and pagination', async () => {
    await listPublicEvents({ from: 'A', to: 'B', limit: 5, cursor: 'c1' });
    const { url } = lastCall();
    expect(url.pathname).toBe('/v1/public/events');
    expect(Object.fromEntries(url.searchParams)).toEqual({
      from: 'A',
      to: 'B',
      limit: '5',
      cursor: 'c1',
    });
  });

  it('login uses the browser-facing API URL', () => {
    vi.stubEnv('VITE_API_URL', 'http://vm.example:8080/');
    vi.stubEnv('API_INTERNAL_URL', 'http://gateway:8080');
    expect(loginUrl('/app/membres')).toBe(
      'http://vm.example:8080/v1/auth/login?redirect=%2Fapp%2Fmembres',
    );
    vi.unstubAllEnvs();
  });

  it('auth endpoints', async () => {
    expect(loginUrl()).toBe('http://localhost:8080/v1/auth/login?redirect=%2Fapp');
    await getAuthConfig();
    expect(lastCall().url.pathname).toBe('/v1/auth/config');
    await getMe();
    expect(lastCall().url.pathname).toBe('/v1/auth/me');
    await devLogin('u', 'p');
    expect(lastCall().init.method).toBe('POST');
    expect(lastCall().init.body).toBe('{"username":"u","password":"p"}');
    await logout();
    expect(lastCall().url.pathname).toBe('/v1/auth/logout');
    expect(lastCall().init.method).toBe('POST');
  });

  it('search', async () => {
    await search('vis');
    expect(lastCall().url.search).toBe('?q=vis');
  });
});
