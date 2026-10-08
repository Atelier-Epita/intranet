import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Bell01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listNotifications } from '../../api/notifications';
import { formatDateTime } from '../../lib/dates';
import { notificationKeys } from '../notifications/queries';
import { useReadActions } from '../notifications/useNotifications';
import { rowLink, Widget, WidgetList, WidgetRow } from './Widget';

/** Latest unread notifications; opening one marks it read. */
export function NotificationsWidget() {
  const { t, i18n } = useTranslation();
  const params = { unread: true, locale: i18n.language, limit: 5 };
  const query = useQuery({
    queryKey: notificationKeys.list(params),
    queryFn: ({ signal }) => listNotifications(params, signal),
  });
  const { markRead } = useReadActions();
  return (
    <Widget
      title={t('dashboard.notifications.title')}
      icon={Bell01}
      more={{ to: '/app/notifications' }}
      query={query}
      empty={t('dashboard.notifications.empty')}
      isEmpty={(page) => page.items.length === 0}
    >
      {(page) => (
        <WidgetList>
          {page.items.map((n) => (
            <WidgetRow
              key={n.id}
              title={
                n.link ? (
                  <Link
                    to={n.link as '/'}
                    className={rowLink}
                    onClick={() => markRead.mutate(n.id)}
                  >
                    {n.title}
                  </Link>
                ) : (
                  n.title
                )
              }
              meta={formatDateTime(n.created_at, i18n.language)}
            />
          ))}
        </WidgetList>
      )}
    </Widget>
  );
}
