import { enc, http, listPage, type Signal } from './client';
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
import type { PageParams } from './types';

const BASE = '/v1/notifications';

/** The caller's notifications, newest first, rendered in `locale`. */
export const listNotifications = (
  params: PageParams & { unread?: boolean; locale: string },
  signal?: Signal,
) => listPage<AppNotification>(BASE, { ...params, unread: params.unread || undefined }, signal);

export const unreadCount = (signal?: Signal) =>
  http.get<{ count: number }>(`${BASE}/unread-count`, signal);

export const markRead = (id: string) => http.post<void>(`${BASE}/${enc(id)}/read`);

export const markAllRead = () => http.post<{ updated: number }>(`${BASE}/read-all`);

export const getPreferences = (signal?: Signal) =>
  http.get<Preferences>(`${BASE}/preferences`, signal);

/** Replaces the channels of the given types (`null` resets a type to its defaults). */
export const updatePreferences = (types: Record<string, Channel[] | null>) =>
  http.put<Preferences>(`${BASE}/preferences`, { types });

export const listWebhooks = (scope: WebhookScope, params: PageParams = {}, signal?: Signal) =>
  listPage<Webhook>(
    `${BASE}/webhooks`,
    { ...params, scope: scope === 'organization' ? scope : undefined },
    signal,
  );

export const createWebhook = (input: WebhookInput) => http.post<Webhook>(`${BASE}/webhooks`, input);

export const updateWebhook = (id: string, patch: WebhookPatch) =>
  http.patch<Webhook>(`${BASE}/webhooks/${enc(id)}`, patch);

export const deleteWebhook = (id: string) => http.delete(`${BASE}/webhooks/${enc(id)}`);

export const testWebhook = (id: string) =>
  http.post<WebhookTestResult>(`${BASE}/webhooks/${enc(id)}/test`);

/** Delivery log of the caller, or of one webhook. */
export const listDeliveries = (
  params: PageParams & { webhook?: string; locale: string },
  signal?: Signal,
) => listPage<Delivery>(`${BASE}/deliveries`, params, signal);

export const listBroadcasts = (params: PageParams = {}, signal?: Signal) =>
  listPage<Broadcast>(`${BASE}/broadcasts`, params, signal);

export const sendBroadcast = (input: BroadcastInput) =>
  http.post<Broadcast>(`${BASE}/broadcasts`, input);
