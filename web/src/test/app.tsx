import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactElement } from 'react';
import { vi } from 'vitest';
import type { Me } from '../api/types';
import { SessionProvider } from '../app/SessionContext';
import { StepUpProvider } from '../app/StepUpDialog';
import { ConfirmProvider } from '../components/overlay/ConfirmDialog';
import type { Lang } from '../lib/cookies';
import { createCan } from '../lib/permissions';
import { jsonResponse, renderWithI18n } from './render';

export interface AppRenderOptions {
  permissions?: string[];
  me?: Partial<Me>;
  lang?: Lang;
}

/** Default signed-in user of the component tests. */
export const testMe: Me = {
  id: 'kc-1',
  display_name: 'Ada Lovelace',
  email: 'ada@example.org',
  locale: 'fr',
  permissions: [],
  can_admin_mode: true,
};

/** Renders `ui` with i18n, a fresh query client (no retry) and a session. */
export function renderApp(ui: ReactElement, options: AppRenderOptions = {}) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const permissions = options.permissions ?? [];
  const me: Me = { ...testMe, permissions, ...options.me };
  const session = { me, can: createCan(permissions) };
  const result = renderWithI18n(
    <QueryClientProvider client={client}>
      <SessionProvider value={session}>
        <ConfirmProvider>
          <StepUpProvider>{ui}</StepUpProvider>
        </ConfirmProvider>
      </SessionProvider>
    </QueryClientProvider>,
    options.lang,
  );
  return { client, me, ...result };
}

/** A recorded API call. */
export interface ApiCall {
  method: string;
  path: string;
  query: URLSearchParams;
  body: unknown;
}

type Handler = unknown | ((call: ApiCall) => unknown);

/** Builds an RFC 9457 problem response. */
export function problem(status: number, code: string, extra: Record<string, unknown> = {}) {
  return new Response(
    JSON.stringify({ type: 'about:blank', title: code, status, code, ...extra }),
    {
      status,
      headers: { 'Content-Type': 'application/problem+json' },
    },
  );
}

/** Empty 204 response. */
export function noContent() {
  return new Response(null, { status: 204 });
}

/**
 * Stubs `fetch` with handlers keyed `"<METHOD> <path>"`. A handler is a JSON value, a
 * `Response`-returning function or a value-returning function; unknown routes answer 404.
 */
export function mockApi(routes: Record<string, Handler>) {
  const calls: ApiCall[] = [];
  const fn = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input));
    const raw = init?.body;
    const call: ApiCall = {
      method: init?.method ?? 'GET',
      path: url.pathname,
      query: url.searchParams,
      body: typeof raw === 'string' ? JSON.parse(raw) : raw,
    };
    calls.push(call);
    const key = `${call.method} ${call.path}`;
    if (!(key in routes)) return problem(404, 'not_found');
    const handler = routes[key];
    const out = typeof handler === 'function' ? await handler(call) : handler;
    return out instanceof Response ? out : jsonResponse(out);
  });
  vi.stubGlobal('fetch', fn);
  return {
    calls,
    fn,
    /** Calls matching `"<METHOD> <path>"`. */
    find: (key: string) => calls.filter((c) => `${c.method} ${c.path}` === key),
  };
}

/** A cursor page. */
export function page<T>(items: T[], next_cursor?: string) {
  return { items, next_cursor };
}
