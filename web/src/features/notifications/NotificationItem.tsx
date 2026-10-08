import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { AppNotification } from '../../api/notificationTypes';
import { formatDateTime } from '../../lib/dates';
import styles from './Notifications.module.css';

export interface NotificationItemProps {
  notification: AppNotification;
  /** Marks the notification as read (opening its link also marks it). */
  onRead: (id: string) => void;
  compact?: boolean;
}

/** One notification: title, body, date, link and read state. */
export function NotificationItem({ notification: n, onRead, compact }: NotificationItemProps) {
  const { t, i18n } = useTranslation();
  const unread = !n.read_at;
  const markIfUnread = () => {
    if (unread) onRead(n.id);
  };
  return (
    <li className={unread ? `${styles.item} ${styles.unread}` : styles.item}>
      <div className={styles.itemHead}>
        <strong className={styles.itemTitle}>
          {n.link ? (
            <Link to={n.link as '/'} onClick={markIfUnread}>
              {n.title}
            </Link>
          ) : (
            n.title
          )}
        </strong>
        {unread && <span className="badge badge-accent">{t('notifications.unreadBadge')}</span>}
      </div>
      {!compact && n.body && <p className={styles.itemBody}>{n.body}</p>}
      <div className={styles.itemFoot}>
        <time dateTime={n.created_at} className="muted">
          {formatDateTime(n.created_at, i18n.language)}
        </time>
        {unread && (
          <button type="button" className="button button-small" onClick={() => onRead(n.id)}>
            {t('notifications.markRead')}
          </button>
        )}
      </div>
    </li>
  );
}
