import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { mockApi, noContent, page } from '../../test/app';
import { notification } from '../../test/notificationFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { NotificationsPage } from './NotificationsPage';

describe('NotificationsPage', () => {
  it('lists, filters unread, paginates and marks as read', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/unread-count': { count: 1 },
      'GET /v1/notifications': (call: { query: URLSearchParams }) =>
        call.query.get('cursor')
          ? page([notification({ id: 'n3', title: 'Plus ancienne', read_at: 'x' })])
          : page([notification()], 'c1'),
      'POST /v1/notifications/n1/read': noContent(),
      'POST /v1/notifications/read-all': { updated: 1 },
    });
    const { router } = renderWithRouter(<NotificationsPage />, { lang: 'en' });
    expect(await screen.findByRole('heading', { name: 'Notifications' })).toBeInTheDocument();
    expect(await screen.findByText('Un problème a été signalé : Scie')).toBeInTheDocument();
    expect(api.find('GET /v1/notifications')[0]?.query.get('locale')).toBe('en');
    expect(await screen.findByText('1 unread notification')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Mark as read' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/n1/read')).toHaveLength(1));
    await user.click(screen.getByRole('button', { name: 'Mark all as read' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/read-all')).toHaveLength(1));
    await user.click(screen.getByRole('button', { name: /Next page/ }));
    expect(await screen.findByText('Plus ancienne')).toBeInTheDocument();
    await user.click(screen.getByLabelText('Unread only'));
    await waitFor(() => expect(api.calls.some((c) => c.query.get('unread') === 'true')).toBe(true));
    expect(currentSearch(router)).toBe('?unread=true');
  });

  it('shows the empty state', async () => {
    mockApi({
      'GET /v1/notifications/unread-count': { count: 0 },
      'GET /v1/notifications': page([]),
    });
    renderWithRouter(<NotificationsPage />);
    expect(await screen.findByText('Aucune notification')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tout marquer comme lu' })).toBeDisabled();
  });
});
