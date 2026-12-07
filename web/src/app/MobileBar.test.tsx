import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { createCan, Permissions } from '../lib/permissions';
import { renderWithI18n } from '../test/render';
import { MobileBar } from './MobileBar';

const navigate = vi.hoisted(() => vi.fn());
vi.mock('@tanstack/react-router', async () => ({
  ...(await import('../test/routerMock')).mockRouterModule(),
  useNavigate: () => navigate,
  useRouterState: ({ select }: { select: (state: unknown) => unknown }) =>
    select({ location: { pathname: '/app/borrowing' } }),
}));

function renderBar(permissions: string[], onMenu = vi.fn()) {
  renderWithI18n(<MobileBar can={createCan(permissions)} menuOpen={false} onMenu={onMenu} />);
  return onMenu;
}

describe('MobileBar', () => {
  it('keeps the two most useful permitted modules and opens the menu', async () => {
    const onMenu = renderBar([Permissions.eventsRead, Permissions.inventoryRead]);
    const bar = screen.getByRole('navigation', { name: 'Accès rapide' });
    expect(
      within(bar)
        .getAllByRole('link')
        .map((link) => link.getAttribute('href')),
    ).toEqual(['/app', '/app/inventory', '/app/events']);
    await userEvent.click(within(bar).getByRole('button', { name: 'Ouvrir le menu' }));
    expect(onMenu).toHaveBeenCalled();
  });

  it('opens an item from its label code and rejects anything else', async () => {
    const user = userEvent.setup();
    renderBar([Permissions.inventoryRead, Permissions.borrowingCreate]);
    await user.click(screen.getByRole('button', { name: 'Scanner / Créer' }));
    const field = await screen.findByRole('textbox', { name: 'Code de l’étiquette' });
    expect(screen.getByRole('link', { name: 'Nouvel emprunt' })).toBeInTheDocument();

    await user.type(field, '??{Enter}');
    expect(screen.getByRole('alert')).toHaveTextContent('Ce code n’est pas reconnu.');
    expect(navigate).not.toHaveBeenCalled();

    await user.clear(field);
    await user.type(field, 'a-7k3qz0md{Enter}');
    expect(navigate).toHaveBeenCalledWith({ href: '/app/q/A-7K3QZ0MD' });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});
