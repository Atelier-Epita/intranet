import { useTranslation } from 'react-i18next';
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

/** Translated notification types; unknown types are returned as is. */
export function useTypeLabel() {
  const { t } = useTranslation();
  return (type: string) =>
    t(`notifications.types.${type}` as 'notifications.label', { defaultValue: type });
}
