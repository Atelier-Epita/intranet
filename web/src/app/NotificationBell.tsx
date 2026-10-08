import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { listNotifications } from '../api/notifications';
import { NotificationItem } from '../features/notifications/NotificationItem';
import local from '../features/notifications/Notifications.module.css';
import { notificationKeys } from '../features/notifications/queries';
import { useReadActions, useUnreadCount } from '../features/notifications/useNotifications';
import styles from './AppShell.module.css';
import { ProblemAlert } from './ProblemAlert';
import { usePopover } from './usePopover';

const RECENT = 5;

/** In-app notification centre entry point: unread count and latest notifications (no browser push). */
export function NotificationBell() {
  const { t, i18n } = useTranslation();
  const { open, setOpen, toggle, ref } = usePopover<HTMLDivElement>();
  const panelId = useId();
  const count = useUnreadCount();
  const params = { unread: false, locale: i18n.language, limit: RECENT };
  const recent = useQuery({
    queryKey: notificationKeys.list(params),
    queryFn: ({ signal }) => listNotifications(params, signal),
    enabled: open,
  });
  const { markRead, markAllRead } = useReadActions();
  const unread = count.data ?? 0;
  const items = recent.data?.items ?? [];

  return (
    <div className={styles.popover} ref={ref}>
      <button
        type="button"
        className={`${styles.iconButton} ${local.bellButton}`}
        aria-expanded={open}
        aria-controls={panelId}
        onClick={toggle}
      >
        <svg
          width="20"
          height="20"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          aria-hidden="true"
        >
          <path d="M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9M13.7 21a2 2 0 0 1-3.4 0" />
        </svg>
        <span className="visually-hidden">{t('notifications.label')}</span>
        {unread > 0 && (
          <span className={local.count}>
            <span aria-hidden="true">{unread > 99 ? '99+' : unread}</span>
            <span className="visually-hidden">{t('notifications.unread', { count: unread })}</span>
          </span>
        )}
      </button>
      <div id={panelId} className={styles.panel} hidden={!open}>
        <div className={styles.panelRow}>
          <h2 className={styles.panelTitle}>{t('notifications.label')}</h2>
          {unread > 0 && (
            <button
              type="button"
              className="button button-small"
              disabled={markAllRead.isPending}
              onClick={() => markAllRead.mutate()}
            >
              {t('notifications.markAllRead')}
            </button>
          )}
        </div>
        {recent.isError && <ProblemAlert error={recent.error} onRetry={() => recent.refetch()} />}
        {recent.isSuccess && items.length === 0 && (
          <p className="muted">{t('notifications.empty')}</p>
        )}
        {items.length > 0 && (
          <ul className={`${local.list} ${local.panelList}`}>
            {items.map((n) => (
              <NotificationItem
                key={n.id}
                notification={n}
                compact
                onRead={(id) => markRead.mutate(id)}
              />
            ))}
          </ul>
        )}
        <p>
          <Link to="/app/notifications" onClick={() => setOpen(false)}>
            {t('notifications.seeAll')}
          </Link>
        </p>
      </div>
    </div>
  );
}
