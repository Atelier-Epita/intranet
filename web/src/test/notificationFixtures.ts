import type {
  AppNotification,
  Broadcast,
  Delivery,
  Preferences,
  Webhook,
} from '../api/notificationTypes';

export function notification(overrides: Partial<AppNotification> = {}): AppNotification {
  return {
    id: 'n1',
    type: 'inventory.issue_reported',
    title: 'Problème signalé',
    body: 'Un problème a été signalé : Scie',
    params: { title: 'Scie' },
    link: '/app/inventory/i1',
    created_at: '2026-10-07T10:00:00Z',
    ...overrides,
  };
}

export const preferences: Preferences = {
  types: [
    {
      type: 'borrowing.overdue',
      category: 'borrowing',
      opt_in: false,
      organization: false,
      default_channels: ['in_app', 'email'],
      channels: ['in_app', 'email'],
      customised: false,
    },
    {
      type: 'events.public_event_created',
      category: 'events',
      opt_in: true,
      organization: true,
      default_channels: [],
      channels: ['discord'],
      customised: true,
    },
    {
      type: 'inventory.stock_low',
      category: 'inventory',
      opt_in: false,
      organization: true,
      default_channels: ['in_app'],
      channels: ['in_app'],
      customised: false,
    },
  ],
};

export function webhook(overrides: Partial<Webhook> = {}): Webhook {
  return {
    id: 'w1',
    scope: 'user',
    owner_id: 'kc-1',
    kind: 'webhook',
    name: 'Mon service',
    url_hint: 'https://example.org',
    types: [],
    locale: 'fr',
    active: true,
    version: 1,
    created_at: '2026-10-07T10:00:00Z',
    updated_at: '2026-10-07T10:00:00Z',
    failure_count: 0,
    ...overrides,
  };
}

export function delivery(overrides: Partial<Delivery> = {}): Delivery {
  return {
    id: 'd1',
    channel: 'webhook',
    webhook_id: 'w1',
    title: 'Test de webhook',
    status: 'failed',
    attempts: 1,
    last_error: 'http_404',
    created_at: '2026-10-07T10:00:00Z',
    ...overrides,
  };
}

export function broadcast(overrides: Partial<Broadcast> = {}): Broadcast {
  return {
    id: 'b1',
    title: 'Fermeture',
    body: 'Atelier fermé lundi',
    sender_id: 'kc-1',
    created_at: '2026-10-07T10:00:00Z',
    ...overrides,
  };
}
