import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { type ApiCall, mockApi, noContent, page, problem } from '../../test/app';
import { delivery, preferences, webhook } from '../../test/notificationFixtures';
import { renderWithRouter } from '../../test/router';
import { webhookUrlError } from './WebhookForm';
import { WebhooksSection } from './WebhooksSection';

afterEach(() => vi.unstubAllGlobals());

async function rowMenu(user: ReturnType<typeof userEvent.setup>, row: number, item: string) {
  const menus = await screen.findAllByRole('button', { name: 'Actions' });
  await user.click(menus[row] as HTMLElement);
  await user.click(await screen.findByRole('menuitem', { name: item }));
}

describe('webhookUrlError', () => {
  it('requires HTTPS and Discord hosts for Discord webhooks', () => {
    expect(webhookUrlError('discord', '')).toBe('required');
    expect(webhookUrlError('discord', 'nope')).toBe('url');
    expect(webhookUrlError('webhook', 'http://example.org')).toBe('url');
    expect(webhookUrlError('discord', 'https://example.org/x')).toBe('url');
    expect(webhookUrlError('discord', 'https://discord.com/api/webhooks/1/x')).toBeUndefined();
    expect(webhookUrlError('webhook', 'https://example.org/hook')).toBeUndefined();
  });
});

describe('WebhooksSection', () => {
  it('tests, toggles, shows deliveries, rotates the secret and deletes', async () => {
    const user = userEvent.setup();
    const api = mockApi({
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
    renderWithRouter(<WebhooksSection scope="user" />);
    const table = await screen.findByRole('grid', { name: 'Webhooks personnels' });
    expect(await within(table).findByText('Désactivé')).toBeInTheDocument();
    expect(within(table).getByText(/Échecs consécutifs/)).toBeInTheDocument();

    await rowMenu(user, 0, 'Tester');
    await waitFor(() =>
      expect(api.find('POST /v1/notifications/webhooks/w1/test')).toHaveLength(1),
    );
    await rowMenu(user, 1, 'Activer');
    await waitFor(() =>
      expect(api.find('PATCH /v1/notifications/webhooks/w2')[0]?.body).toEqual({ active: true }),
    );
    await rowMenu(user, 0, 'Désactiver');
    await waitFor(() => expect(api.find('PATCH /v1/notifications/webhooks/w1')).toHaveLength(1));

    await rowMenu(user, 0, 'Historique des envois');
    const log = await screen.findByRole('dialog', { name: 'Historique des envois' });
    expect(await within(log).findByText('http_404', { selector: 'code' })).toBeInTheDocument();
    expect(api.find('GET /v1/notifications/deliveries')[0]?.query.get('webhook')).toBe('w1');
    await user.keyboard('{Escape}');

    await rowMenu(user, 0, 'Nouveau secret');
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Nouveau secret' })).getByRole('button', {
        name: 'Nouveau secret',
      }),
    );
    const secret = await screen.findByRole('dialog', { name: 'Secret' });
    expect(within(secret).getByText('Secret de signature de « Mon service »')).toBeVisible();
    await user.click(within(secret).getByRole('button', { name: "J'ai copié le secret" }));

    await rowMenu(user, 0, 'Supprimer');
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Supprimer' })).getByRole('button', {
        name: 'Supprimer',
      }),
    );
    await waitFor(() => expect(api.find('DELETE /v1/notifications/webhooks/w1')).toHaveLength(1));
  });

  it('creates a personal webhook with validation and shows the secret once', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/webhooks': page([]),
      'POST /v1/notifications/webhooks': { ...webhook({ id: 'w9', name: 'Nouveau' }), secret: 's' },
    });
    renderWithRouter(<WebhooksSection scope="user" />);
    expect(await screen.findByText('Aucun webhook.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouveau webhook' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau webhook' });
    await user.click(within(dialog).getByRole('button', { name: 'Créer le webhook' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Nouveau');
    await user.type(
      within(dialog).getByRole('textbox', { name: /^Adresse/ }),
      'https://example.org/api/webhooks/1',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Créer le webhook' }));
    expect(within(dialog).getByText(/Adresse HTTPS invalide/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /^Discord\s*Type/ }));
    await user.click(await screen.findByRole('option', { name: 'Webhook signé' }));
    expect(within(dialog).getByText(/X-Atl-Signature/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Langue des messages/ }));
    await user.click(await screen.findByRole('option', { name: 'English' }));
    await user.click(within(dialog).getByRole('button', { name: 'Créer le webhook' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/webhooks')).toHaveLength(1));
    expect(api.find('POST /v1/notifications/webhooks')[0]?.body).toEqual({
      scope: 'user',
      kind: 'webhook',
      name: 'Nouveau',
      url: 'https://example.org/api/webhooks/1',
      locale: 'en',
    });
    expect(await screen.findByRole('dialog', { name: 'Secret' })).toBeInTheDocument();
  });

  it('creates organisation webhooks with a type filter and maps server errors', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      'GET /v1/notifications/webhooks': page([]),
      'GET /v1/notifications/preferences': preferences,
      'POST /v1/notifications/webhooks': () =>
        fail
          ? problem(422, 'validation_failed', { fields: { url: 'invalid' } })
          : webhook({ scope: 'organization', kind: 'discord' }),
    });
    renderWithRouter(<WebhooksSection scope="organization" />);
    await user.click(await screen.findByRole('button', { name: 'Nouveau webhook' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau webhook' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Salon');
    await user.type(
      within(dialog).getByRole('textbox', { name: /^Adresse/ }),
      'https://discord.com/api/webhooks/1/x',
    );
    await user.click(await within(dialog).findByRole('checkbox', { name: /stock/i }));
    expect(within(dialog).queryByRole('checkbox', { name: /retard/i })).toBeNull();
    await user.click(within(dialog).getByRole('button', { name: 'Créer le webhook' }));
    expect(await within(dialog).findByText('Valeur invalide.')).toBeInTheDocument();
    fail = false;
    await user.click(within(dialog).getByRole('button', { name: 'Créer le webhook' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/webhooks')).toHaveLength(2));
    expect(api.find('POST /v1/notifications/webhooks')[1]?.body).toMatchObject({
      scope: 'organization',
      types: ['inventory.stock_low'],
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });
});
