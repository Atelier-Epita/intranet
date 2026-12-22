import { expect, vi } from 'vitest';
import { jsonResponse } from './render';

/** `[call, '<METHOD> <path>', body, query]`; query values are strings. */
export type EndpointCase = [
  call: () => Promise<unknown>,
  route: string,
  body?: unknown,
  query?: Record<string, string>,
];

/** Runs every call and checks the exact request it sends; the API answers an empty page. */
export async function expectRequests(cases: EndpointCase[]) {
  const fetchMock = vi.fn<typeof fetch>(async () => jsonResponse({ items: [] }));
  vi.stubGlobal('fetch', fetchMock);
  for (const [call, route, body, query = {}] of cases) {
    await call();
    const [input, init] = fetchMock.mock.lastCall ?? [];
    const url = new URL(String(input));
    const sent = init?.body;
    expect({
      route: `${init?.method} ${url.pathname}`,
      body: typeof sent === 'string' ? JSON.parse(sent) : sent,
      query: Object.fromEntries(url.searchParams),
    }).toEqual({ route, body, query });
  }
  expect(fetchMock).toHaveBeenCalledTimes(cases.length);
}
