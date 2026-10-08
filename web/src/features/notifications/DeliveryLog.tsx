import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listDeliveries } from '../../api/notifications';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { notificationKeys } from './queries';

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
  return (
    <div>
      <h4>{t('notifications.deliveries.title')}</h4>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('notifications.deliveries.empty')}</p>
          ) : (
            <div className="table-wrap">
              <table className="table">
                <thead>
                  <tr>
                    <th scope="col">{t('notifications.deliveries.date')}</th>
                    <th scope="col">{t('notifications.deliveries.notification')}</th>
                    <th scope="col">{t('notifications.deliveries.state')}</th>
                    <th scope="col">{t('notifications.deliveries.attempts')}</th>
                  </tr>
                </thead>
                <tbody>
                  {page.items.map((d) => (
                    <tr key={d.id}>
                      <td>{formatDateTime(d.sent_at ?? d.created_at, i18n.language)}</td>
                      <td>{d.title}</td>
                      <td>
                        <span className={d.status === 'failed' ? 'badge badge-danger' : 'badge'}>
                          {t(`notifications.deliveries.status.${d.status}`)}
                        </span>{' '}
                        {d.last_error && <code>{d.last_error}</code>}
                      </td>
                      <td>{d.attempts}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )
        }
      </QueryState>
      {query.data && <Pagination {...pager.props(query.data.next_cursor)} />}
    </div>
  );
}
