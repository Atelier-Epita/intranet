import { configure, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ApiCall } from '../../test/app';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { broadcast, preferences, webhook } from '../../test/notificationFixtures';
import { NotificationsAdminPage, validLink } from './NotificationsAdminPage';

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

const manage = 'notifications.webhook.manage';
const send = 'notifications.broadcast.send';

describe('validLink', () => {
  it('accepts intranet paths only', () => {
    expect(validLink('')).toBe(true);
    expect(validLink('/')).toBe(true);
    expect(validLink('/app/events')).toBe(true);
    expect(validLink('//evil.test')).toBe(false);
    expect(validLink('https://evil.test')).toBe(false);
  });
});

describe('NotificationsAdminPage', () => {
  it('sends broadcasts', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/broadcasts': page([broadcast()]),
      'POST /v1/notifications/broadcasts': (call: ApiCall) =>
        broadcast({ id: 'b2', ...(call.body as object) }),
    });
    renderApp(<NotificationsAdminPage />, { permissions: [send] });
    expect(await screen.findByText('Fermeture')).toBeInTheDocument();
    expect(screen.queryByText("Webhooks de l'organisation")).toBeNull();
    await user.type(screen.getByLabelText(/^Lien/), 'javascript:x');
    await user.click(screen.getByRole('button', { name: "Envoyer l'annonce" }));
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    expect(screen.getByText('Valeur invalide.')).toBeInTheDocument();
    await user.clear(screen.getByLabelText(/^Lien/));
    await user.type(screen.getByLabelText(/^Lien/), '/app/events');
    await user.type(screen.getByLabelText(/^Titre/), 'Expo');
    await user.type(screen.getByLabelText(/^Message/), 'Samedi');
    await user.click(screen.getByRole('button', { name: "Envoyer l'annonce" }));
    await waitFor(() => expect(api.find('POST /v1/notifications/broadcasts')).toHaveLength(1));
    expect(api.find('POST /v1/notifications/broadcasts')[0]?.body).toEqual({
      title: 'Expo',
      body: 'Samedi',
      link: '/app/events',
    });
    expect(await screen.findByText('Annonce envoyée.')).toBeInTheDocument();
  });

  it('reports broadcast errors and empty history', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/notifications/broadcasts': page([]),
      'POST /v1/notifications/broadcasts': problem(503, 'unavailable'),
    });
    renderApp(<NotificationsAdminPage />, { permissions: [send] });
    expect(await screen.findByText('Aucune annonce envoyée.')).toBeInTheDocument();
    await user.type(screen.getByLabelText(/^Titre/), 'T');
    await user.type(screen.getByLabelText(/^Message/), 'B');
    await user.click(screen.getByRole('button', { name: "Envoyer l'annonce" }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('creates organisation webhooks with a type filter', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/preferences': preferences,
      'GET /v1/notifications/webhooks': page([
        webhook({ scope: 'organization', kind: 'discord', name: 'Serveur' }),
      ]),
      'POST /v1/notifications/webhooks': webhook({
        id: 'w5',
        scope: 'organization',
        kind: 'discord',
        name: 'Salon',
      }),
    });
    renderApp(<NotificationsAdminPage />, { permissions: [manage] });
    expect(await screen.findByText('Serveur')).toBeInTheDocument();
    expect(api.find('GET /v1/notifications/webhooks')[0]?.query.get('scope')).toBe('organization');
    expect(screen.queryByRole('button', { name: 'Nouveau secret' })).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Nouveau webhook' }));
    await user.click(await screen.findByLabelText('Stock bas'));
    await user.click(screen.getByLabelText('Stock bas'));
    await user.click(screen.getByLabelText('Nouvel événement public'));
    expect(screen.queryByLabelText('Emprunt en retard')).toBeNull();
    await user.type(screen.getByLabelText(/^Nom/), 'Salon');
    await user.type(screen.getByLabelText(/^Adresse/), 'https://discord.com/api/webhooks/1/x');
    await user.click(screen.getByRole('button', { name: 'Créer le webhook' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/webhooks')).toHaveLength(1));
    expect(api.find('POST /v1/notifications/webhooks')[0]?.body).toEqual({
      scope: 'organization',
      kind: 'discord',
      name: 'Salon',
      url: 'https://discord.com/api/webhooks/1/x',
      locale: 'fr',
      types: ['events.public_event_created'],
    });
  });
});
