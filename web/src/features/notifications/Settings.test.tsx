import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { type ApiCall, mockApi, page, problem } from '../../test/app';
import { preferences } from '../../test/notificationFixtures';
import { renderWithRouter } from '../../test/router';
import { NotificationSettings } from './NotificationSettings';

afterEach(() => vi.unstubAllGlobals());

describe('NotificationSettings', () => {
  it('summarises, edits in a modal and resets the preference matrix', async () => {
    const user = userEvent.setup();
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
    renderWithRouter(<NotificationSettings />);
    expect(await screen.findByText('Emprunt en retard')).toBeInTheDocument();
    expect(document.getElementById('notifications')).not.toBeNull();
    expect(screen.getByText(/sur inscription/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Modifier les préférences' }));
    const dialog = await screen.findByRole('dialog', { name: 'Modifier les préférences' });
    const overdue = within(dialog).getByRole('group', { name: 'Emprunt en retard' });
    await user.click(within(overdue).getByRole('checkbox', { name: 'E-mail' }));
    const stock = within(dialog).getByRole('group', { name: 'Stock bas' });
    await user.click(within(stock).getByRole('checkbox', { name: 'Discord' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer les préférences' }));
    await waitFor(() => expect(api.find('PUT /v1/notifications/preferences')).toHaveLength(1));
    expect(api.find('PUT /v1/notifications/preferences')[0]?.body).toEqual({
      types: {
        'borrowing.overdue': ['in_app'],
        'events.public_event_created': ['discord'],
        'inventory.stock_low': ['in_app', 'discord'],
      },
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    await user.click(screen.getByRole('button', { name: 'Valeurs par défaut' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Valeurs par défaut' })).getByRole(
        'button',
        { name: 'Valeurs par défaut' },
      ),
    );
    await waitFor(() => expect(api.find('PUT /v1/notifications/preferences')).toHaveLength(2));
    expect(api.find('PUT /v1/notifications/preferences')[1]?.body).toEqual({
      types: { 'events.public_event_created': null },
    });
  });

  it('reports save errors in the modal', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/notifications/preferences': preferences,
      'PUT /v1/notifications/preferences': problem(503, 'unavailable'),
      'GET /v1/notifications/webhooks': page([]),
    });
    renderWithRouter(<NotificationSettings />, { url: '/?modal=notification-prefs' });
    const dialog = await screen.findByRole('dialog', { name: 'Modifier les préférences' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer les préférences' }));
    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
  });
});
