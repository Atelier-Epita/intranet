import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { createCan, Permissions } from '../lib/permissions';
import { renderWithI18n } from '../test/render';
import { MobileBar } from './MobileBar';

vi.mock('@tanstack/react-router', async () => ({
  ...(await import('../test/routerMock')).mockRouterModule(),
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

  it('offers the shortcuts next to the reader', async () => {
    const user = userEvent.setup();
    renderBar([Permissions.inventoryRead, Permissions.borrowingCreate]);
    await user.click(screen.getByRole('button', { name: 'Scanner un QR code ou créer' }));
    const sheet = await screen.findByRole('dialog', { name: 'Scanner un QR code' });
    expect(within(sheet).getByRole('link', { name: 'Nouvel emprunt' })).toBeInTheDocument();
    expect(within(sheet).getByRole('textbox', { name: 'Code de l’étiquette' })).toBeInTheDocument();
  });

  it('only offers the shortcuts to members who cannot read the inventory', async () => {
    renderBar([Permissions.borrowingCreate]);
    await userEvent.click(screen.getByRole('button', { name: 'Scanner un QR code ou créer' }));
    expect(await screen.findByRole('link', { name: 'Nouvel emprunt' })).toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
  });
});
