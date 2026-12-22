import { it } from 'vitest';
import { expectRequests } from '../test/endpoints';
import * as api from './notifications';

const N = '/v1/notifications';

it('calls the notification endpoints', () => {
  const types = { 'borrowing.overdue': ['email' as const], 'events.public_event_created': null };
  const webhook = {
    scope: 'user',
    kind: 'discord',
    name: 'D',
    url: 'https://discord.com/api/webhooks/1',
  } as const;
  return expectRequests([
    [
      () => api.listNotifications({ unread: true, locale: 'en', limit: 5, cursor: 'c' }),
      `GET ${N}`,
      undefined,
      { unread: 'true', locale: 'en', limit: '5', cursor: 'c' },
    ],
    [
      () => api.listNotifications({ unread: false, locale: 'fr' }),
      `GET ${N}`,
      undefined,
      { locale: 'fr' },
    ],
    [() => api.unreadCount(), `GET ${N}/unread-count`],
    [() => api.markRead('a/b'), `POST ${N}/a%2Fb/read`],
    [() => api.markAllRead(), `POST ${N}/read-all`],
    [() => api.getPreferences(), `GET ${N}/preferences`],
    [() => api.updatePreferences(types), `PUT ${N}/preferences`, { types }],
    [() => api.listWebhooks('user'), `GET ${N}/webhooks`],
    [
      () => api.listWebhooks('organization', { limit: 2 }),
      `GET ${N}/webhooks`,
      undefined,
      { scope: 'organization', limit: '2' },
    ],
    [() => api.createWebhook(webhook), `POST ${N}/webhooks`, webhook],
    [() => api.updateWebhook('w1', { active: false }), `PATCH ${N}/webhooks/w1`, { active: false }],
    [() => api.testWebhook('w1'), `POST ${N}/webhooks/w1/test`],
    [() => api.deleteWebhook('w1'), `DELETE ${N}/webhooks/w1`],
    [
      () => api.listDeliveries({ webhook: 'w1', locale: 'fr' }),
      `GET ${N}/deliveries`,
      undefined,
      { webhook: 'w1', locale: 'fr' },
    ],
    [() => api.listBroadcasts(), `GET ${N}/broadcasts`],
    [
      () => api.sendBroadcast({ title: 't', body: 'b' }),
      `POST ${N}/broadcasts`,
      { title: 't', body: 'b' },
    ],
  ]);
});
