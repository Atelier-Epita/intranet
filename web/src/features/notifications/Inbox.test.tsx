import { configure, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { NotificationBell } from '../../app/NotificationBell';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { notification } from '../../test/notificationFixtures';
import { NotificationsPage } from './NotificationsPage';
import { POLL_BASE_MS, POLL_MAX_MS, pollDelay, typeLabelKey } from './queries';

configure({ asyncUtilTimeout: 3000 });
vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);
afterEach(() => vi.unstubAllGlobals());

describe('polling', () => {
  it('backs off after failures', () => {
    expect(pollDelay(0)).toBe(POLL_BASE_MS);
    expect(pollDelay(2)).toBe(POLL_BASE_MS * 4);
    expect(pollDelay(50)).toBe(POLL_MAX_MS);
    expect(typeLabelKey('borrowing.overdue')).toBe('notifications.types.borrowing.overdue');
  });
});

describe('NotificationBell', () => {
  it('shows the unread count, the latest notifications and reads them', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/notifications/unread-count': { count: 2 },
      'GET /v1/notifications': page([
        notification(),
        notification({
          id: 'n2',
          title: 'Annonce',
          link: undefined,
          read_at: '2026-10-07T11:00:00Z',
        }),
      ]),
      'POST /v1/notifications/n1/read': noContent(),
      'POST /v1/notifications/read-all': { updated: 2 },
    });
    renderApp(<NotificationBell />);
    expect(await screen.findByText('2 notifications non lues')).toBeInTheDocument();
    expect(api.find('GET /v1/notifications')).toHaveLength(0);
    const button = screen.getByRole('button', { name: /^Notifications/ });
    await user.click(button);
    expect(await screen.findByRole('link', { name: 'Problème signalé' })).toHaveAttribute(
      'href',
      '/app/inventory/i1',
    );
    expect(api.find('GET /v1/notifications')[0]?.query.get('limit')).toBe('5');
    expect(screen.getByText('Annonce')).toBeInTheDocument();
    await user.click(screen.getByRole('link', { name: 'Problème signalé' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/n1/read')).toHaveLength(1));
    // Following a link closes the panel.
    await waitFor(() => expect(button).toHaveAttribute('aria-expanded', 'false'));
    await user.click(button);
    await user.click(await screen.findByRole('button', { name: 'Tout marquer comme lu' }));
    await waitFor(() => expect(api.find('POST /v1/notifications/read-all')).toHaveLength(1));
    expect(screen.getByRole('link', { name: 'Voir toutes les notifications' })).toHaveAttribute(
      'href',
      '/app/notifications',
    );
    await user.keyboard('{Escape}');
    expect(button).toHaveAttribute('aria-expanded', 'false');
  });

  it('shows an empty panel and survives errors', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/notifications/unread-count': problem(503, 'unavailable'),
      'GET /v1/notifications': page([]),
    });
    renderApp(<NotificationBell />);
    await user.click(screen.getByRole('button', { name: /^Notifications/ }));
    expect(await screen.findByText('Aucune notification')).toBeVisible();
    expect(screen.queryByText(/non lue/)).toBeNull();
  });

  it('caps the badge and reports list errors', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/notifications/unread-count': { count: 120 },
      'GET /v1/notifications': problem(500, 'boom'),
    });
    renderApp(<NotificationBell />);
    expect(await screen.findByText('99+')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /^Notifications/ }));
    expect(await screen.findByRole('button', { name: 'Réessayer' })).toBeInTheDocument();
  });
});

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
    renderApp(<NotificationsPage />, { lang: 'en' });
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
  });

  it('shows the empty state', async () => {
    mockApi({
      'GET /v1/notifications/unread-count': { count: 0 },
      'GET /v1/notifications': page([]),
    });
    renderApp(<NotificationsPage />);
    expect(await screen.findByText('Aucune notification')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tout marquer comme lu' })).toBeDisabled();
  });
});
