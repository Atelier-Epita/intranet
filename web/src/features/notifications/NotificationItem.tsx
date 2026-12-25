import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { AppNotification } from '../../api/notificationTypes';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';

export interface NotificationItemProps {
  notification: AppNotification;
  /** Marks the notification as read (opening its link also marks it). */
  onRead: (id: string) => void;
  compact?: boolean;
}

/** One notification: title (link), body, date and read state. */
export function NotificationItem({ notification: n, onRead, compact }: NotificationItemProps) {
  const { t, i18n } = useTranslation();
  const unread = !n.read_at;
  const markIfUnread = () => {
    if (unread) onRead(n.id);
  };
  return (
    <li
      className={cx(
        'border-secondary relative flex flex-col gap-1 border-b py-3 last:border-b-0',
        compact ? 'px-0' : 'px-4 sm:px-5',
        unread && 'bg-brand-primary/40',
      )}
    >
      {unread && (
        <span
          aria-hidden="true"
          className="bg-brand-solid absolute top-0 bottom-0 left-0 w-1 rounded-r"
        />
      )}
      <div className="flex flex-wrap items-start justify-between gap-2">
        <p
          className={cx(
            'min-w-0 flex-1 text-sm break-words',
            unread ? 'font-semibold' : 'font-medium',
            'text-primary',
          )}
        >
          {n.link ? (
            <Link
              to={n.link as '/'}
              onClick={markIfUnread}
              className="outline-focus-ring hover:underline focus-visible:outline-2"
            >
              {n.title}
            </Link>
          ) : (
            n.title
          )}
        </p>
        {unread && <StatusBadge tone="brand">{t('notifications.unreadBadge')}</StatusBadge>}
      </div>
      {!compact && n.body && (
        <p className="text-tertiary text-sm break-words whitespace-pre-line">{n.body}</p>
      )}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <time dateTime={n.created_at} className="text-tertiary text-xs">
          {formatDateTime(n.created_at, i18n.language)}
        </time>
        {unread && (
          <Button color="link-color" size="sm" onPress={() => onRead(n.id)}>
            {t('notifications.markRead')}
          </Button>
        )}
      </div>
    </li>
  );
}
