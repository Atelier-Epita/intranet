import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mockApi } from '../test/app';
import { jsonResponse } from '../test/render';
import { setAdminMode } from './adminMode';
import {
  ApiError,
  buildUrl,
  download,
  isAbortError,
  request,
  setUnauthorizedHandler,
} from './client';

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  fetchMock.mockReset();
});

function lastInit(): RequestInit {
  return fetchMock.mock.calls.at(-1)?.[1] ?? {};
}

describe('buildUrl', () => {
  it('uses the default base URL and skips empty values', () => {
    expect(buildUrl('/v1/x', { a: 1, b: '', c: undefined, d: null, e: false })).toBe(
      'http://localhost:8080/v1/x?a=1&e=false',
    );
  });

  it('uses VITE_API_URL without trailing slash', () => {
    vi.stubEnv('VITE_API_URL', 'https://api.example.org/');
    expect(buildUrl('/v1/x')).toBe('https://api.example.org/v1/x');
  });
});

describe('request', () => {
  it('sends credentials and parses JSON', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ ok: true }));
    await expect(request('/v1/a')).resolves.toEqual({ ok: true });
    expect(lastInit().credentials).toBe('include');
    expect(lastInit().method).toBe('GET');
    expect((lastInit().headers as Record<string, string>)['X-Atl-Admin-Mode']).toBeUndefined();
  });

  it('serialises the body as JSON', async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }));
    await expect(request('/v1/a', { method: 'POST', body: { x: 1 } })).resolves.toBeUndefined();
    expect(lastInit().body).toBe('{"x":1}');
    expect((lastInit().headers as Record<string, string>)['Content-Type']).toBe('application/json');
  });

  it('sends FormData bodies without a JSON content type', async () => {
    fetchMock.mockResolvedValue(jsonResponse({}));
    const body = new FormData();
    await request('/up', { method: 'POST', body });
    expect(lastInit().body).toBe(body);
    expect((lastInit().headers as Record<string, string>)['Content-Type']).toBeUndefined();
  });

  it('returns undefined on an empty 200 body', async () => {
    fetchMock.mockResolvedValue(new Response('', { status: 200 }));
    await expect(request('/v1/a')).resolves.toBeUndefined();
  });

  it('adds the admin mode header when enabled', async () => {
    setAdminMode(true);
    fetchMock.mockResolvedValue(jsonResponse({}));
    await request('/v1/a');
    expect((lastInit().headers as Record<string, string>)['X-Atl-Admin-Mode']).toBe('1');
  });

  it('throws ApiError with the problem details', async () => {
    const problem = {
      type: 'urn:x',
      title: 'Forbidden',
      status: 403,
      code: 'forbidden',
      detail: 'No',
    };
    fetchMock.mockResolvedValue(jsonResponse(problem, { status: 403 }));
    const err = await request('/v1/a').catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(403);
    expect((err as ApiError).code).toBe('forbidden');
    expect((err as ApiError).message).toBe('No');
  });

  it('builds a fallback problem when the body is not JSON', async () => {
    fetchMock.mockResolvedValue(new Response('oops', { status: 502, statusText: 'Bad Gateway' }));
    const err = (await request('/v1/a').catch((e: unknown) => e)) as ApiError;
    expect(err.problem).toEqual({ type: 'about:blank', title: 'Bad Gateway', status: 502 });
  });

  it('wraps network failures', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));
    const err = (await request('/v1/a').catch((e: unknown) => e)) as ApiError;
    expect(err.status).toBe(0);
    expect(err.code).toBe('network_error');
  });

  it('rethrows aborts untouched', async () => {
    fetchMock.mockRejectedValue(new DOMException('aborted', 'AbortError'));
    const err = await request('/v1/a').catch((e: unknown) => e);
    expect(isAbortError(err)).toBe(true);
    expect(isAbortError(new Error('x'))).toBe(false);
  });
});

describe('unauthorized handler', () => {
  afterEach(() => setUnauthorizedHandler(undefined));

  it('runs on 401 with the request path, then throws', async () => {
    const handler = vi.fn();
    setUnauthorizedHandler(handler);
    fetchMock.mockResolvedValue(
      jsonResponse({ title: 'Unauthorized', status: 401 }, { status: 401 }),
    );
    await expect(request('/v1/x')).rejects.toBeInstanceOf(ApiError);
    expect(handler).toHaveBeenCalledWith('/v1/x');
  });

  it('does not run on other errors', async () => {
    const handler = vi.fn();
    setUnauthorizedHandler(handler);
    fetchMock.mockResolvedValue(jsonResponse({ title: 'Forbidden', status: 403 }, { status: 403 }));
    await expect(request('/v1/x')).rejects.toBeInstanceOf(ApiError);
    expect(handler).not.toHaveBeenCalled();
  });
});

describe('download', () => {
  it('parses encoded file names and falls back', async () => {
    mockApi({
      'GET /a': () =>
        new Response('x', {
          headers: { 'Content-Disposition': "attachment; filename*=UTF-8''r%C3%A9sum%C3%A9.csv" },
        }),
      'GET /b': () => new Response('y'),
    });
    expect((await download('/a', 'fallback')).filename).toBe('résumé.csv');
    const res = await download('/b', 'fallback.json');
    expect(res.filename).toBe('fallback.json');
    expect(await res.blob.text()).toBe('y');
  });

  it('throws problems on failure', async () => {
    mockApi({});
    await expect(download('/missing', 'f')).rejects.toMatchObject({ status: 404 });
  });
});
