import { act, fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { isAdminMode, setAdminMode } from '../api/adminMode';
import type { Me } from '../api/types';
import { PrefsProvider } from '../components/PrefsProvider';
import { createCan, Permissions } from '../lib/permissions';
import { jsonResponse, renderWithI18n } from '../test/render';
import { routerMock } from '../test/routerMock';
import { NotificationBell } from './NotificationBell';
import { SearchBar } from './SearchBar';
import { SideNav } from './SideNav';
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
  vi.unstubAllGlobals();
  vi.useRealTimers();
  routerMock.navigate.mockClear();
  setAdminMode(false);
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
    renderWithI18n(<SideNav can={createCan(me.permissions)} id="nav" open onNavigate={vi.fn()} />);
    const links = screen.getAllByRole('link').map((l) => l.textContent);
    expect(links).toEqual(['Tableau de bord', 'Membres']);
  });
});

describe('UserMenu', () => {
  function renderMenu(user: Me = me) {
    return renderWithI18n(
      <PrefsProvider initialTheme="light">
        <UserMenu me={user} />
      </PrefsProvider>,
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
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }));
    renderMenu({ ...me, can_admin_mode: false, avatar_url: '/a.webp' });
    await userEvent.click(screen.getByRole('button', { name: /Menu utilisateur/ }));
    expect(screen.queryByRole('switch')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Se déconnecter' }));
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/v1/auth/logout');
    expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/' });
  });
});

describe('NotificationBell', () => {
  it('opens an empty notification panel and closes on outside click', async () => {
    renderWithI18n(<NotificationBell />);
    const button = screen.getByRole('button', { name: 'Notifications' });
    await userEvent.click(button);
    expect(screen.getByText('Aucune notification')).toBeVisible();
    fireEvent.pointerDown(document.body);
    expect(button).toHaveAttribute('aria-expanded', 'false');
  });
});
