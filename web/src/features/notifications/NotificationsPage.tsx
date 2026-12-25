import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Bell01, CheckDone01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listNotifications } from '../../api/notifications';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { ToggleField } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { Pagination } from '../../components/Pagination';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlToggle } from '../../lib/useUrlFilters';
import { NotificationItem } from './NotificationItem';
import { notificationKeys } from './queries';
import { useReadActions, useUnreadCount } from './useNotifications';

/** Notification centre: every notification of the user, newest first, with read actions. */
export function NotificationsPage() {
  const { t, i18n } = useTranslation();
  const [unreadOnly, setUnreadOnly] = useUrlToggle('unread');
  const { query, pagination } = usePagedList(
    [...notificationKeys.all, 'list'],
    { unread: unreadOnly, locale: i18n.language },
    listNotifications,
    { limit: null },
  );
  const count = useUnreadCount();
  const { markRead, markAllRead } = useReadActions();
  const error = markRead.error ?? markAllRead.error;

  return (
    <section aria-labelledby="notifications-title" data-ui>
      <PageHeader
        titleId="notifications-title"
        title={t('notifications.page.title')}
        description={
          <>
            {t('notifications.page.lead')}{' '}
            <Link
              to="/app/profile"
              search={{ tab: 'notifications' }}
              className="text-brand-secondary font-semibold hover:underline"
            >
              {t('notifications.page.settings')}
            </Link>
          </>
        }
        actions={
          <Button
            color="secondary"
            iconLeading={CheckDone01}
            isDisabled={!count.data}
            isLoading={markAllRead.isPending}
            onPress={() => markAllRead.mutate()}
          >
            {t('notifications.markAllRead')}
          </Button>
        }
      />
      <FilterBar
        end={
          count.data ? (
            <span className="text-tertiary text-sm">
              {t('notifications.unread', { count: count.data })}
            </span>
          ) : undefined
        }
      >
        <ToggleField
          className="sm:!w-auto"
          label={t('notifications.onlyUnread')}
          checked={unreadOnly}
          onChange={setUnreadOnly}
        />
      </FilterBar>
      {error && (
        <div className="mb-4">
          <ProblemAlert error={error} />
        </div>
      )}
      <Card bodyClassName="p-0 sm:p-0" aria-label={t('notifications.page.title')}>
        <QueryState query={query} lines={6}>
          {(page) =>
            page.items.length === 0 ? (
              <EmptyState icon={Bell01} title={t('notifications.empty')} />
            ) : (
              <ul>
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
        {query.data && <Pagination {...pagination} className="border-secondary border-t px-4" />}
      </Card>
    </section>
  );
}
