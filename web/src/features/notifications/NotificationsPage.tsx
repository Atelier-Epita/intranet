import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listNotifications } from '../../api/notifications';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { NotificationItem } from './NotificationItem';
import styles from './Notifications.module.css';
import { notificationKeys } from './queries';
import { useReadActions, useUnreadCount } from './useNotifications';

/** Notification centre: every notification of the user, newest first, with read actions. */
export function NotificationsPage() {
  const { t, i18n } = useTranslation();
  const [unreadOnly, setUnreadOnly] = useState(false);
  const pager = useCursorPagination(String(unreadOnly));
  const params = { unread: unreadOnly, cursor: pager.cursor, locale: i18n.language };
  const query = useQuery({
    queryKey: notificationKeys.list(params),
    queryFn: ({ signal }) => listNotifications(params, signal),
    placeholderData: keepPreviousData,
  });
  const count = useUnreadCount();
  const { markRead, markAllRead } = useReadActions();
  const error = markRead.error ?? markAllRead.error;

  return (
    <section aria-labelledby="notifications-title">
      <div className="page-header">
        <h1 id="notifications-title">{t('notifications.page.title')}</h1>
        <button
          type="button"
          className="button"
          disabled={!count.data || markAllRead.isPending}
          onClick={() => markAllRead.mutate()}
        >
          {t('notifications.markAllRead')}
        </button>
      </div>
      <p className="muted">
        {t('notifications.page.lead')}{' '}
        <Link to={'/app/profile' as '/'} hash="notifications">
          {t('notifications.page.settings')}
        </Link>
      </p>
      <div className="toolbar">
        <label className="choice">
          <input
            type="checkbox"
            checked={unreadOnly}
            onChange={(e) => setUnreadOnly(e.target.checked)}
          />{' '}
          {t('notifications.onlyUnread')}
        </label>
        {count.data ? (
          <span className="muted">{t('notifications.unread', { count: count.data })}</span>
        ) : null}
      </div>
      {error ? <ProblemAlert error={error} /> : null}
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('notifications.empty')}</p>
          ) : (
            <ul className={styles.list}>
              {page.items.map((n) => (
                <NotificationItem
                  key={n.id}
                  notification={n}
                  onRead={(id) => markRead.mutate(id)}
                />
              ))}
            </ul>
          )
        }
      </QueryState>
      {query.data && <Pagination {...pager.props(query.data.next_cursor)} />}
    </section>
  );
}
