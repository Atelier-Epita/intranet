import { pageQuery, request } from './client';
import type {
  AppNotification,
  Broadcast,
  BroadcastInput,
  Channel,
  Delivery,
  Preferences,
  Webhook,
  WebhookInput,
  WebhookPatch,
  WebhookScope,
  WebhookTestResult,
} from './notificationTypes';
import type { Page, PageParams } from './types';

const BASE = '/v1/notifications';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

/** The caller's notifications, newest first, rendered in `locale`. */
export function listNotifications(
  params: PageParams & { unread?: boolean; locale: string },
  signal?: Signal,
) {
  return request<Page<AppNotification>>(BASE, {
    query: { unread: params.unread || undefined, locale: params.locale, ...pageQuery(params) },
    signal,
  });
}

export function unreadCount(signal?: Signal): Promise<{ count: number }> {
  return request(`${BASE}/unread-count`, { signal });
}

export function markRead(id: string): Promise<void> {
  return request(`${BASE}/${enc(id)}/read`, { method: 'POST' });
}

export function markAllRead(): Promise<{ updated: number }> {
  return request(`${BASE}/read-all`, { method: 'POST' });
}

export function getPreferences(signal?: Signal): Promise<Preferences> {
  return request(`${BASE}/preferences`, { signal });
}

/** Replaces the channels of the given types (`null` resets a type to its defaults). */
export function updatePreferences(types: Record<string, Channel[] | null>): Promise<Preferences> {
  return request(`${BASE}/preferences`, { method: 'PUT', body: { types } });
}

export function listWebhooks(scope: WebhookScope, params: PageParams = {}, signal?: Signal) {
  return request<Page<Webhook>>(`${BASE}/webhooks`, {
    query: { scope: scope === 'organization' ? scope : undefined, ...pageQuery(params) },
    signal,
  });
}

export function createWebhook(input: WebhookInput): Promise<Webhook> {
  return request(`${BASE}/webhooks`, { method: 'POST', body: input });
}

export function updateWebhook(id: string, patch: WebhookPatch): Promise<Webhook> {
  return request(`${BASE}/webhooks/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deleteWebhook(id: string): Promise<void> {
  return request(`${BASE}/webhooks/${enc(id)}`, { method: 'DELETE' });
}

export function testWebhook(id: string): Promise<WebhookTestResult> {
  return request(`${BASE}/webhooks/${enc(id)}/test`, { method: 'POST' });
}

/** Delivery log of the caller, or of one webhook. */
export function listDeliveries(
  params: PageParams & { webhook?: string; locale: string },
  signal?: Signal,
) {
  return request<Page<Delivery>>(`${BASE}/deliveries`, {
    query: { webhook: params.webhook, locale: params.locale, ...pageQuery(params) },
    signal,
  });
}

export function listBroadcasts(params: PageParams = {}, signal?: Signal) {
  return request<Page<Broadcast>>(`${BASE}/broadcasts`, { query: pageQuery(params), signal });
}

export function sendBroadcast(input: BroadcastInput): Promise<Broadcast> {
  return request(`${BASE}/broadcasts`, { method: 'POST', body: input });
}
