import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { broadcast } from '../../test/notificationFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { NotificationsAdminPage, validLink } from './NotificationsAdminPage';

afterEach(() => vi.unstubAllGlobals());

describe('NotificationsAdminPage', () => {
  it('accepts intranet paths only', () => {
    expect(validLink('')).toBe(true);
    expect(validLink('/')).toBe(true);
    expect(validLink('/app/events')).toBe(true);
    expect(validLink('//evil.example')).toBe(false);
    expect(validLink('https://evil.example')).toBe(false);
    expect(validLink(`/${'a'.repeat(500)}`)).toBe(false);
  });

  it('sends broadcasts from a modal', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/broadcasts': page([broadcast()]),
      'POST /v1/notifications/broadcasts': broadcast({ id: 'b2' }),
    });
    const { router } = renderWithRouter(<NotificationsAdminPage />, {
      url: '/app/admin/notifications',
      permissions: [Permissions.broadcastSend],
    });
    expect(await screen.findByText('Fermeture')).toBeInTheDocument();
    expect(screen.queryByText("Webhooks de l'organisation")).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Nouvelle annonce' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle annonce' });
    expect(currentSearch(router)).toBe('?modal=broadcast');
    await user.type(within(dialog).getByRole('textbox', { name: /^Lien/ }), 'https://x');
    await user.click(within(dialog).getByRole('button', { name: "Envoyer l'annonce" }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    expect(within(dialog).getByText('Valeur invalide.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: /^Titre/ }), 'Fermeture');
    await user.type(within(dialog).getByRole('textbox', { name: /^Message/ }), 'Lundi');
    const link = within(dialog).getByRole('textbox', { name: /^Lien/ });
    await user.clear(link);
    await user.type(link, '/app/events');
    await user.click(within(dialog).getByRole('button', { name: "Envoyer l'annonce" }));
    await waitFor(() => expect(api.find('POST /v1/notifications/broadcasts')).toHaveLength(1));
    expect(api.find('POST /v1/notifications/broadcasts')[0]?.body).toEqual({
      title: 'Fermeture',
      body: 'Lundi',
      link: '/app/events',
    });
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('reports broadcast errors and shows both sections with both permissions', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/notifications/broadcasts': page([]),
      'GET /v1/notifications/webhooks': page([]),
      'POST /v1/notifications/broadcasts': () => problem(429, 'rate_limited'),
    });
    renderWithRouter(<NotificationsAdminPage />, {
      url: '/app/admin/notifications?modal=broadcast',
      permissions: [Permissions.broadcastSend, Permissions.webhookManage],
    });
    expect(await screen.findByText("Webhooks de l'organisation")).toBeInTheDocument();
    expect(await screen.findByText('Aucune annonce envoyée.')).toBeInTheDocument();
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle annonce' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Titre/ }), 'T');
    await user.type(within(dialog).getByRole('textbox', { name: /^Message/ }), 'B');
    await user.click(within(dialog).getByRole('button', { name: "Envoyer l'annonce" }));
    expect(await within(dialog).findByText(/Trop de requêtes/)).toBeInTheDocument();
  });
});
