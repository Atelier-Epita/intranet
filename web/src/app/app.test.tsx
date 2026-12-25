import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { isAdminMode } from '../api/adminMode';
import type { Me } from '../api/types';
import { PrefsProvider } from '../components/PrefsProvider';
import { Toaster } from '../components/toast';
import { createCan, Permissions } from '../lib/permissions';
import { jsonResponse, renderWithI18n } from '../test/render';
import { routerMock } from '../test/routerMock';
import { SearchBar } from './SearchBar';
import { SideNav } from './SideNav';
import { browser } from './signOut';
import { UserMenu } from './UserMenu';

vi.mock('@tanstack/react-router', async () =>
  (await import('../test/routerMock')).mockRouterModule(),
);

const fetchMock = vi.fn<typeof fetch>();

const me: Me = {
  id: 'kc-1',
  display_name: 'Ada Lovelace',
  email: 'ada@example.org',
  locale: 'fr',
  permissions: [Permissions.membersRead],
  can_admin_mode: true,
};

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  fetchMock.mockReset();
});

describe('SearchBar', () => {
  it('shows results under the bar and navigates with the keyboard', async () => {
    vi.useFakeTimers();
    fetchMock.mockResolvedValue(
      jsonResponse({
        items: [
          {
            type: 'project',
            id: 'p1',
            title: 'Robot',
            subtitle: 'Projet',
            url: '/app/projects/p1',
          },
        ],
      }),
    );
    renderWithI18n(<SearchBar />);
    const input = screen.getByRole('combobox', { name: "Rechercher dans l'intranet" });
    fireEvent.change(input, { target: { value: 'rob' } });
    await act(() => vi.advanceTimersByTimeAsync(300));
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/v1/search?q=rob');
    const listbox = screen.getByRole('listbox');
    expect(within(listbox).getByRole('option', { name: /Robot/ })).toBeInTheDocument();
    expect(input).toHaveAttribute('aria-expanded', 'true');

    fireEvent.keyDown(input, { key: 'ArrowDown' });
    expect(input).toHaveAttribute('aria-activedescendant', expect.stringContaining('-0'));
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(routerMock.navigate).toHaveBeenCalledWith({ href: '/app/projects/p1' });
  });

  it('handles errors and empty results gracefully', async () => {
    vi.useFakeTimers();
    fetchMock.mockResolvedValueOnce(jsonResponse({ title: 'Down', status: 503 }, { status: 503 }));
    renderWithI18n(<SearchBar />);
    const input = screen.getByRole('combobox');
    fireEvent.change(input, { target: { value: 'abc' } });
    await act(() => vi.advanceTimersByTimeAsync(300));
    expect(screen.getByRole('status')).toHaveTextContent(
      'La recherche est indisponible pour le moment.',
    );

    fetchMock.mockResolvedValueOnce(jsonResponse({ items: [] }));
    fireEvent.change(input, { target: { value: 'abcd' } });
    await act(() => vi.advanceTimersByTimeAsync(300));
    expect(screen.getByRole('status')).toHaveTextContent('Aucun résultat');

    fireEvent.keyDown(input, { key: 'Escape' });
    expect(input).toHaveAttribute('aria-expanded', 'false');
  });

  it('does not search below 2 characters', async () => {
    vi.useFakeTimers();
    renderWithI18n(<SearchBar />);
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'a' } });
    await act(() => vi.advanceTimersByTimeAsync(1000));
    expect(fetchMock).not.toHaveBeenCalled();
  });
});

describe('SideNav', () => {
  it('hides modules the user cannot access', () => {
    renderWithI18n(<SideNav can={createCan(me.permissions)} id="nav" onNavigate={vi.fn()} />);
    const nav = screen.getByRole('navigation', { name: 'Modules' });
    const links = within(nav)
      .getAllByRole('link')
      .map((l) => l.textContent);
    expect(links).toEqual(['Tableau de bord', 'Membres']);
  });
});

describe('UserMenu', () => {
  /** Answers by path; the rest is 404. */
  function api(routes: Record<string, () => Response | Promise<Response>>) {
    fetchMock.mockImplementation(async (input) => {
      const answer = routes[new URL(String(input)).pathname];
      return answer ? answer() : jsonResponse({ title: 'x', status: 404 }, { status: 404 });
    });
  }

  beforeEach(() => routerMock.navigate.mockClear());

  function renderMenu(user: Me = me) {
    return renderWithI18n(
      <QueryClientProvider client={new QueryClient()}>
        <PrefsProvider initialTheme="light">
          <UserMenu me={user} />
          <Toaster />
        </PrefsProvider>
      </QueryClientProvider>,
    );
  }

  it('toggles admin mode and changes preferences', async () => {
    renderMenu();
    const trigger = screen.getByRole('button', { name: /Menu utilisateur/ });
    await userEvent.click(trigger);
    expect(trigger).toHaveAttribute('aria-expanded', 'true');

    await userEvent.click(screen.getByRole('switch', { name: 'Mode administrateur' }));
    expect(isAdminMode()).toBe(true);
    expect(routerMock.invalidate).toHaveBeenCalled();

    await userEvent.click(screen.getByRole('button', { name: 'Thème sombre' }));
    expect(document.documentElement.dataset.theme).toBe('dark');
    expect(document.cookie).toContain('theme=dark');

    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Langue' }), 'en');
    expect(document.cookie).toContain('lang=en');
    expect(screen.getByRole('button', { name: 'Log out' })).toBeInTheDocument();

    await userEvent.keyboard('{Escape}');
    expect(trigger).toHaveAttribute('aria-expanded', 'false');
  });

  it('hides admin mode when not allowed and logs out', async () => {
    sessionStorage.setItem('atl-borrowing-draft', '{}');
    api({ '/v1/auth/logout': () => new Response(null, { status: 204 }) });
    renderMenu({ ...me, can_admin_mode: false });
    await userEvent.click(screen.getByRole('button', { name: /Menu utilisateur/ }));
    expect(screen.queryByRole('switch')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Se déconnecter' }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/' }));
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBeNull();
  });

  it('follows the logout page of the identity provider', async () => {
    const assign = vi.spyOn(browser, 'assign').mockImplementation(() => {});
    api({ '/v1/auth/logout': () => jsonResponse({ end_session_url: 'https://idp.test/out?a=1' }) });
    renderMenu();
    await userEvent.click(screen.getByRole('button', { name: /Menu utilisateur/ }));
    await userEvent.click(screen.getByRole('button', { name: 'Se déconnecter' }));
    await waitFor(() => expect(assign).toHaveBeenCalledWith('https://idp.test/out?a=1'));
    expect(routerMock.navigate).not.toHaveBeenCalled();
  });

  it.each([
    ['the network fails', () => Promise.reject(new TypeError('offline'))],
    ['the server fails', () => jsonResponse({ title: 'Down', status: 503 }, { status: 503 })],
  ])('says so and stays signed in when %s', async (_, answer) => {
    sessionStorage.setItem('atl-borrowing-draft', '{}');
    api({ '/v1/auth/logout': answer });
    renderMenu();
    await userEvent.click(screen.getByRole('button', { name: /Menu utilisateur/ }));
    await userEvent.click(screen.getByRole('button', { name: 'Se déconnecter' }));
    expect(await screen.findByText('La déconnexion a échoué')).toBeInTheDocument();
    expect(routerMock.navigate).not.toHaveBeenCalled();
    expect(sessionStorage.getItem('atl-borrowing-draft')).toBe('{}');
  });

  it('shows the intranet photo, never the picture of the login provider', async () => {
    api({
      '/v1/members/me': () => jsonResponse({ id: 'kc-1', avatar_key: 'f1' }),
      '/v1/files/f1/url': () => jsonResponse({ url: 'https://s3.test/f1' }),
    });
    const { container } = renderMenu({ ...me, avatar_url: 'https://lh3.googleusercontent.com/a' });
    await waitFor(() =>
      expect(container.querySelector('img')).toHaveAttribute('src', 'https://s3.test/f1'),
    );
    expect(container.innerHTML).not.toContain('googleusercontent');
    expect(container.querySelector('img')).toHaveAttribute('referrerpolicy', 'no-referrer');
  });
});
