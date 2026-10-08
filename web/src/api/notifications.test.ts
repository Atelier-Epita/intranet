import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { jsonResponse } from '../test/render';
import {
  createWebhook,
  deleteWebhook,
  getPreferences,
  listBroadcasts,
  listDeliveries,
  listNotifications,
  listWebhooks,
  markAllRead,
  markRead,
  sendBroadcast,
  testWebhook,
  unreadCount,
  updatePreferences,
  updateWebhook,
} from './notifications';

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  fetchMock.mockImplementation(async () => jsonResponse({ items: [] }));
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

function lastCall(): { url: URL; init: RequestInit } {
  const [url, init] = fetchMock.mock.calls.at(-1) ?? [];
  return { url: new URL(String(url)), init: init ?? {} };
}

describe('notifications endpoints', () => {
  it('inbox', async () => {
    await listNotifications({ unread: true, locale: 'en', limit: 5, cursor: 'c' });
    expect(lastCall().url.pathname).toBe('/v1/notifications');
    expect(Object.fromEntries(lastCall().url.searchParams)).toEqual({
      unread: 'true',
      locale: 'en',
      limit: '5',
      cursor: 'c',
    });
    await listNotifications({ unread: false, locale: 'fr' });
    expect(lastCall().url.searchParams.has('unread')).toBe(false);
    await unreadCount();
    expect(lastCall().url.pathname).toBe('/v1/notifications/unread-count');
    await markRead('a/b');
    expect(lastCall().url.pathname).toBe('/v1/notifications/a%2Fb/read');
    expect(lastCall().init.method).toBe('POST');
    await markAllRead();
    expect(lastCall().url.pathname).toBe('/v1/notifications/read-all');
  });

  it('preferences', async () => {
    await getPreferences();
    expect(lastCall().url.pathname).toBe('/v1/notifications/preferences');
    await updatePreferences({
      'borrowing.overdue': ['email'],
      'events.public_event_created': null,
    });
    expect(lastCall().init.method).toBe('PUT');
    expect(JSON.parse(String(lastCall().init.body))).toEqual({
      types: { 'borrowing.overdue': ['email'], 'events.public_event_created': null },
    });
  });

  it('webhooks and deliveries', async () => {
    await listWebhooks('user');
    expect(lastCall().url.searchParams.has('scope')).toBe(false);
    await listWebhooks('organization', { limit: 2 });
    expect(lastCall().url.searchParams.get('scope')).toBe('organization');
    await createWebhook({
      scope: 'user',
      kind: 'discord',
      name: 'D',
      url: 'https://discord.com/api/webhooks/1',
    });
    expect(lastCall().init.method).toBe('POST');
    await updateWebhook('w1', { active: false });
    expect(lastCall().init.method).toBe('PATCH');
    expect(lastCall().url.pathname).toBe('/v1/notifications/webhooks/w1');
    await testWebhook('w1');
    expect(lastCall().url.pathname).toBe('/v1/notifications/webhooks/w1/test');
    fetchMock.mockImplementationOnce(async () => new Response(null, { status: 204 }));
    await deleteWebhook('w1');
    expect(lastCall().init.method).toBe('DELETE');
    await listDeliveries({ webhook: 'w1', locale: 'fr' });
    expect(Object.fromEntries(lastCall().url.searchParams)).toEqual({
      webhook: 'w1',
      locale: 'fr',
    });
  });

  it('broadcasts', async () => {
    await listBroadcasts();
    expect(lastCall().url.pathname).toBe('/v1/notifications/broadcasts');
    await sendBroadcast({ title: 't', body: 'b' });
    expect(lastCall().init.method).toBe('POST');
  });
});
