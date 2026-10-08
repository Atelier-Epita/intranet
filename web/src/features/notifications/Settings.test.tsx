import { configure, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ApiCall } from '../../test/app';
import { mockApi, page, renderApp } from '../../test/app';
import { preferences } from '../../test/notificationFixtures';
import { NotificationSettings } from './NotificationSettings';

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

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
});
