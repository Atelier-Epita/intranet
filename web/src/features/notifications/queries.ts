import type { WebhookScope } from '../../api/notificationTypes';

/** Query keys of the notifications module. */
export const notificationKeys = {
  all: ['notifications'] as const,
  unread: ['notifications', 'unread'] as const,
  list: (params: { unread: boolean; cursor?: string; locale: string; limit?: number }) =>
    ['notifications', 'list', params] as const,
  prefs: ['notifications', 'prefs'] as const,
  webhooks: (scope: WebhookScope) => ['notifications', 'webhooks', scope] as const,
  deliveries: (webhook: string) => ['notifications', 'deliveries', webhook] as const,
  broadcasts: ['notifications', 'broadcasts'] as const,
};

/** First unread-count polling interval. */
export const POLL_BASE_MS = 60_000;
/** Longest polling interval, reached after consecutive failures. */
export const POLL_MAX_MS = 15 * 60_000;

/** Polling delay after `failures` consecutive errors: doubles each time, capped. */
export function pollDelay(failures: number): number {
  return Math.min(POLL_BASE_MS * 2 ** Math.max(0, failures), POLL_MAX_MS);
}

/** i18n key of a notification type label (`borrowing.due_soon` → `notifications.types.borrowing.due_soon`). */
export function typeLabelKey(type: string) {
  return `notifications.types.${type}` as const;
}
