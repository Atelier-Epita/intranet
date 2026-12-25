import { screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '../api/client';
import { ErrorView, NotFound } from '../components/StatusViews';
import { createI18n } from '../i18n';
import { pageHead } from '../lib/head';
import { createCan, Permissions } from '../lib/permissions';
import { jsonResponse, renderWithI18n } from '../test/render';
import { guard } from './guard';
import { queryClient, shouldRetry } from './queryClient';
import { loadSession } from './session';

vi.mock('@tanstack/react-router', async () =>
  (await import('../test/routerMock')).mockRouterModule(),
);

const fetchMock = vi.fn<typeof fetch>();
const me = {
  id: 'kc-1',
  display_name: 'Ada',
  email: 'ada@example.org',
  locale: 'fr',
  permissions: [],
  can_admin_mode: false,
};

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  queryClient.clear();
});

afterEach(() => {
  fetchMock.mockReset();
});

describe('loadSession', () => {
  it('returns the current user', async () => {
    fetchMock.mockResolvedValue(jsonResponse(me));
    await expect(loadSession('/app')).resolves.toEqual(me);
  });

  it('removes what another user left in the tab, not what the same user did', async () => {
    fetchMock.mockImplementation(async () => jsonResponse(me));
    await loadSession('/app');
    sessionStorage.setItem('atl-borrowing-draft', '{}');
    queryClient.clear();
    await loadSession('/app');
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBe('{}');

    fetchMock.mockImplementation(async () => jsonResponse({ ...me, id: 'kc-2' }));
    queryClient.clear();
    await loadSession('/app');
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBeNull();
  });

  it('redirects to the login page on 401', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({ title: 'Unauthorized', status: 401 }, { status: 401 }),
    );
    await expect(loadSession('/app/projects')).rejects.toEqual({
      redirect: { to: '/login', search: { redirect: '/app/projects' } },
    });
  });

  it('rethrows other errors', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ title: 'Nope', status: 403 }, { status: 403 }));
    await expect(loadSession('/app')).rejects.toBeInstanceOf(ApiError);
  });
});

describe('queryClient retry policy', () => {
  it('does not retry client errors', () => {
    const problem = (status: number) => new ApiError({ type: 'about:blank', title: 'x', status });
    expect(shouldRetry(0, problem(404))).toBe(false);
    expect(shouldRetry(0, problem(503))).toBe(true);
    expect(shouldRetry(2, problem(503))).toBe(false);
    expect(shouldRetry(0, new Error('network'))).toBe(true);
  });
});

describe('guard', () => {
  it('redirects users lacking the permission', () => {
    const check = guard(Permissions.financeRead);
    expect(() => check({ context: { can: createCan([Permissions.financeRead]) } })).not.toThrow();
    expect(() => check({ context: { can: createCan([]) } })).toThrow();
  });
});

describe('views', () => {
  it('renders not found and error views', () => {
    const reset = vi.fn();
    renderWithI18n(
      <>
        <NotFound />
        <ErrorView reset={reset} />
      </>,
    );
    expect(screen.getByText('Page introuvable')).toBeInTheDocument();
    screen.getByRole('button', { name: 'Réessayer' }).click();
    expect(reset).toHaveBeenCalled();
  });

  it('builds translated page heads', () => {
    const head = pageHead('home')({
      match: { context: { i18n: createI18n('en') }, pathname: '/' },
    });
    expect(head.meta[0]).toEqual({ title: "L'Atelier — EPITA makerspace" });
    expect(head.meta).toContainEqual({ property: 'og:locale', content: 'en_GB' });
  });
});
