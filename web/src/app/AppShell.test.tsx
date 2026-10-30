import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAdminMode } from '../api/adminMode';
import { PrefsProvider } from '../components/PrefsProvider';
import { createCan, Permissions } from '../lib/permissions';
import { testMe } from '../test/app';
import { renderWithI18n } from '../test/render';
import { AppShell } from './AppShell';
import { initials } from './UserMenu';

vi.mock('@tanstack/react-router', async () =>
  (await import('../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  setAdminMode(false);
});

function renderShell() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => Response.json({ count: 0 })),
  );
  const permissions = [Permissions.eventsRead];
  return renderWithI18n(
    <PrefsProvider initialTheme="light">
      <AppShell me={{ ...testMe, permissions }} can={createCan(permissions)} />
    </PrefsProvider>,
  );
}

describe('AppShell', () => {
  it('renders the top bar, the sidebar and the outlet in a legacy-flow main', () => {
    renderShell();
    expect(screen.getByRole('combobox', { name: "Rechercher dans l'intranet" })).toBeVisible();
    const nav = screen.getByRole('navigation', { name: 'Modules' });
    expect(within(nav).getByRole('link', { name: 'Événements' })).toHaveAttribute(
      'href',
      '/app/events',
    );
    expect(within(nav).getByText('Espace de travail')).toBeInTheDocument();
    expect(within(nav).queryByText('Gestion')).not.toBeInTheDocument();
    const main = screen.getByRole('main');
    expect(main).toHaveClass('legacy-flow');
    expect(within(main).getByTestId('outlet')).toBeInTheDocument();
    expect(screen.queryByText('Mode administrateur activé')).not.toBeInTheDocument();
  });

  it('opens the navigation drawer and closes it after navigating', async () => {
    const user = userEvent.setup();
    renderShell();
    const toggle = screen.getByRole('button', { name: 'Ouvrir le menu' });
    await user.click(toggle);
    const drawer = await screen.findByRole('dialog', { name: 'Modules' });
    await user.click(within(drawer).getByRole('link', { name: 'Tableau de bord' }));
    expect(screen.queryByRole('dialog', { name: 'Modules' })).not.toBeInTheDocument();

    await user.click(toggle);
    await user.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Fermer le menu' }),
    );
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows the admin mode banner', () => {
    setAdminMode(true);
    renderShell();
    expect(screen.getByRole('status')).toHaveTextContent('Mode administrateur activé');
  });
});

describe('initials', () => {
  it('keeps the first letters of the first two words', () => {
    expect(initials('ada  lovelace byron')).toBe('AL');
    expect(initials('Zoé')).toBe('Z');
    expect(initials('  ')).toBe('');
  });
});
