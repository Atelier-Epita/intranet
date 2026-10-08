import { configure, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ApiCall } from '../../test/app';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { delivery, preferences, webhook } from '../../test/notificationFixtures';
import { NotificationSettings } from './NotificationSettings';
import { webhookUrlError } from './WebhookForm';

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

describe('webhookUrlError', () => {
  it('requires HTTPS and Discord hosts for Discord webhooks', () => {
    expect(webhookUrlError('webhook', '')).toBe('required');
    expect(webhookUrlError('webhook', 'nope')).toBe('url');
    expect(webhookUrlError('webhook', 'http://example.org')).toBe('url');
    expect(webhookUrlError('discord', 'https://example.org/api/webhooks/1')).toBe('url');
    expect(webhookUrlError('discord', 'https://discord.com/api/webhooks/1/x')).toBeUndefined();
    expect(webhookUrlError('webhook', 'https://example.org/h')).toBeUndefined();
  });
});

describe('NotificationSettings', () => {
  it('saves and resets the preference matrix', async () => {
    const user = userEvent.setup();
    window.location.hash = '#notifications';
    const api = mockApi({
      'GET /v1/notifications/preferences': preferences,
      'PUT /v1/notifications/preferences': (call: ApiCall) => ({
        types: preferences.types.map((p) => ({
          ...p,
          channels:
            (call.body as { types: Record<string, string[] | null> }).types[p.type] ??
            p.default_channels,
        })),
      }),
      'GET /v1/notifications/webhooks': page([]),
    });
    const { container } = renderApp(<NotificationSettings />);
    expect(container.querySelector('#notifications')).not.toBeNull();
    const email = await screen.findByRole('checkbox', { name: 'Emprunt en retard — E-mail' });
    expect(email).toBeChecked();
    expect(screen.getByText(/sur inscription/)).toBeInTheDocument();
    await user.click(email);
    await user.click(screen.getByRole('checkbox', { name: 'Stock bas — Discord' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer les préférences' }));
    await waitFor(() => expect(api.find('PUT /v1/notifications/preferences')).toHaveLength(1));
    expect(api.find('PUT /v1/notifications/preferences')[0]?.body).toEqual({
      types: {
        'borrowing.overdue': ['in_app'],
        'events.public_event_created': ['discord'],
        'inventory.stock_low': ['in_app', 'discord'],
      },
    });
    expect(await screen.findByText('Préférences enregistrées.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Valeurs par défaut' }));
    await waitFor(() => expect(api.find('PUT /v1/notifications/preferences')).toHaveLength(2));
    expect(api.find('PUT /v1/notifications/preferences')[1]?.body).toEqual({
      types: { 'events.public_event_created': null },
    });
    window.location.hash = '';
  });

  it('manages personal webhooks', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/preferences': preferences,
      'GET /v1/notifications/webhooks': page([
        webhook(),
        webhook({
          id: 'w2',
          kind: 'discord',
          name: 'Discord',
          active: false,
          failure_count: 3,
          last_status: 'http_404',
          last_attempt_at: '2026-10-07T10:00:00Z',
        }),
      ]),
      'POST /v1/notifications/webhooks': (call: ApiCall) => ({
        ...webhook({ id: 'w9', name: 'Nouveau' }),
        secret: 'whsec_x',
        body: call.body,
      }),
      'PATCH /v1/notifications/webhooks/w1': (call: ApiCall) =>
        (call.body as { rotate_secret?: boolean }).rotate_secret
          ? webhook({ secret: 'whsec_new' })
          : webhook({ active: false }),
      'PATCH /v1/notifications/webhooks/w2': webhook({ id: 'w2', active: true }),
      'POST /v1/notifications/webhooks/w1/test': {
        delivery_id: 'd1',
        status: 'failed',
        error: 'http_404',
      },
      'POST /v1/notifications/webhooks/w2/test': { delivery_id: 'd2', status: 'sent' },
      'DELETE /v1/notifications/webhooks/w1': noContent(),
      'GET /v1/notifications/deliveries': page([delivery()]),
    });
    renderApp(<NotificationSettings />);
    const rows = await screen.findAllByRole('listitem');
    const first = rows[0] as HTMLElement;
    const second = rows[1] as HTMLElement;
    expect(within(second).getByText('Désactivé')).toBeInTheDocument();
    expect(within(second).getByText(/Échecs consécutifs/)).toBeInTheDocument();

    await user.click(within(first).getByRole('button', { name: 'Tester' }));
    expect(await screen.findByText("Échec de l'envoi : http_404")).toBeInTheDocument();
    await user.click(within(second).getByRole('button', { name: 'Tester' }));
    expect(await screen.findByText('Notification de test envoyée.')).toBeInTheDocument();
    await user.click(within(second).getByRole('button', { name: 'Activer' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/notifications/webhooks/w2')[0]?.body).toEqual({ active: true }),
    );
    await user.click(within(first).getByRole('button', { name: 'Désactiver' }));
    await waitFor(() => expect(api.find('PATCH /v1/notifications/webhooks/w1')).toHaveLength(1));

    await user.click(within(first).getByRole('button', { name: 'Historique des envois' }));
    expect(await screen.findByText('http_404', { selector: 'code' })).toBeInTheDocument();
    expect(api.find('GET /v1/notifications/deliveries')[0]?.query.get('webhook')).toBe('w1');

    await user.click(within(first).getByRole('button', { name: 'Nouveau secret' }));
    await user.click(within(first).getByRole('button', { name: /Confirmer.*Nouveau secret/ }));
    expect(await screen.findByText('Secret de signature de « Mon service » :')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: "J'ai copié le secret" }));

    await user.click(within(first).getByRole('button', { name: 'Supprimer' }));
    await user.click(within(first).getByRole('button', { name: /Confirmer.*Supprimer/ }));
    await waitFor(() => expect(api.find('DELETE /v1/notifications/webhooks/w1')).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Nouveau webhook' }));
    await user.click(screen.getByRole('button', { name: 'Créer le webhook' }));
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await user.type(screen.getByLabelText(/^Nom/), 'Nouveau');
    await user.type(screen.getByLabelText(/^Adresse/), 'https://example.org/api/webhooks/1');
    await user.click(screen.getByRole('button', { name: 'Créer le webhook' }));
    expect(await screen.findByText(/Adresse HTTPS invalide/)).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Type'), 'webhook');
    expect(screen.getByText(/X-Atl-Signature/)).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Langue des messages'), 'en');
    await user.click(screen.getByRole('button', { name: 'Créer le webhook' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/webhooks')).toHaveLength(1));
    expect(api.find('POST /v1/notifications/webhooks')[0]?.body).toEqual({
      scope: 'user',
      kind: 'webhook',
      name: 'Nouveau',
      url: 'https://example.org/api/webhooks/1',
      locale: 'en',
    });
    expect(await screen.findByText('Secret de signature de « Nouveau » :')).toBeInTheDocument();
  });

  it('maps server errors and cancels the form', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/notifications/preferences': preferences,
      'PUT /v1/notifications/preferences': problem(503, 'unavailable'),
      'GET /v1/notifications/webhooks': page([]),
      'POST /v1/notifications/webhooks': problem(422, 'validation_failed', {
        fields: { url: 'invalid' },
      }),
    });
    renderApp(<NotificationSettings />);
    expect(await screen.findByText('Aucun webhook.')).toBeInTheDocument();
    await user.click(await screen.findByRole('button', { name: 'Enregistrer les préférences' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouveau webhook' }));
    await user.type(screen.getByLabelText(/^Nom/), 'D');
    await user.type(screen.getByLabelText(/^Adresse/), 'https://discord.com/api/webhooks/1/x');
    await user.click(screen.getByRole('button', { name: 'Créer le webhook' }));
    expect(await screen.findByText(/Adresse HTTPS invalide|Valeur invalide/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.queryByRole('button', { name: 'Créer le webhook' })).toBeNull();
  });
});
