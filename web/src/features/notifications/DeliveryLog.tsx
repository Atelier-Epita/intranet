import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listDeliveries } from '../../api/notifications';
import type { Delivery } from '../../api/notificationTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { notificationKeys } from './queries';

const TONES: Record<Delivery['status'], StatusTone> = {
  pending: 'gray',
  sent: 'success',
  failed: 'error',
};

/** Delivery log of one webhook, newest first. */
export function DeliveryLog({ webhook }: { webhook: string }) {
  const { t, i18n } = useTranslation();
  const pager = useCursorPagination();
  const query = useQuery({
    queryKey: [...notificationKeys.deliveries(webhook), pager.cursor, i18n.language],
    queryFn: ({ signal }) =>
      listDeliveries({ webhook, cursor: pager.cursor, locale: i18n.language, limit: 10 }, signal),
    placeholderData: keepPreviousData,
  });
  const columns: Column<Delivery>[] = [
    {
      id: 'date',
      header: t('notifications.deliveries.date'),
      cell: (d) => formatDateTime(d.sent_at ?? d.created_at, i18n.language),
    },
    {
      id: 'title',
      header: t('notifications.deliveries.notification'),
      isRowHeader: true,
      cell: (d) => d.title,
    },
    {
      id: 'state',
      header: t('notifications.deliveries.state'),
      cell: (d) => (
        <span className="flex flex-col items-start gap-1">
          <StatusBadge tone={TONES[d.status]}>
            {t(`notifications.deliveries.status.${d.status}`)}
          </StatusBadge>
          {d.last_error && <code className="break-all text-xs">{d.last_error}</code>}
        </span>
      ),
    },
    {
      id: 'attempts',
      header: t('notifications.deliveries.attempts'),
      hideBelow: 'sm',
      cell: (d) => d.attempts,
    },
  ];
  return (
    <DataTable
      label={t('notifications.deliveries.title')}
      columns={columns}
      rows={query.data?.items}
      getRowId={(d) => d.id}
      isLoading={query.isPending}
      error={query.error}
      onRetry={() => query.refetch()}
      empty={<EmptyState compact title={t('notifications.deliveries.empty')} />}
      pagination={pager.props(query.data?.next_cursor)}
    />
  );
}
