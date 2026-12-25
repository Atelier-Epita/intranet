import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Bell01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listNotifications } from '../api/notifications';
import { NotificationItem } from '../features/notifications/NotificationItem';
import { notificationKeys } from '../features/notifications/queries';
import { useReadActions, useUnreadCount } from '../features/notifications/useNotifications';
import { HeaderPopover } from './HeaderPopover';
import { ProblemAlert } from './ProblemAlert';
import { iconButton } from './styles';

const RECENT = 5;

/** In-app notification centre entry point: unread count and latest notifications (no browser push). */
export function NotificationBell() {
  const { t, i18n } = useTranslation();
  const [open, setOpen] = useState(false);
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
    <HeaderPopover
      label={t('notifications.label')}
      isOpen={open}
      onOpenChange={setOpen}
      triggerClassName={`${iconButton} outline-focus-ring focus-visible:outline-2`}
      trigger={
        <>
          <Bell01 className="size-5" aria-hidden="true" />
          <span className="sr-only">{t('notifications.label')}</span>
          {unread > 0 && (
            <span className="bg-brand-500 absolute top-0.5 right-0.5 min-w-[1.125rem] rounded-full px-1 text-[0.6875rem] leading-[1.125rem] font-bold text-black">
              <span aria-hidden="true">{unread > 99 ? '99+' : unread}</span>
              <span className="sr-only">{t('notifications.unread', { count: unread })}</span>
            </span>
          )}
        </>
      }
    >
      {(close) => (
        <div className="flex flex-col">
          <div className="border-secondary flex items-center justify-between gap-2 border-b px-4 py-3">
            <h2 className="text-md text-primary font-semibold">{t('notifications.label')}</h2>
            {unread > 0 && (
              <button
                type="button"
                className="text-brand-secondary hover:bg-primary_hover cursor-pointer rounded-md px-2 py-1 text-sm font-semibold disabled:opacity-50"
                disabled={markAllRead.isPending}
                onClick={() => markAllRead.mutate()}
              >
                {t('notifications.markAllRead')}
              </button>
            )}
          </div>
          {/* Following a notification link navigates away: close the panel. */}
          {/* biome-ignore lint/a11y/noStaticElementInteractions: delegated from the links (keyboard activation fires click). */}
          {/* biome-ignore lint/a11y/useKeyWithClickEvents: delegated from the links (keyboard activation fires click). */}
          <div
            className="px-4"
            onClick={(e) => {
              if ((e.target as HTMLElement).closest('a')) close();
            }}
          >
            {recent.isError && (
              <div className="py-3">
                <ProblemAlert error={recent.error} onRetry={() => recent.refetch()} />
              </div>
            )}
            {recent.isSuccess && items.length === 0 && (
              <p className="text-tertiary py-6 text-center text-sm">{t('notifications.empty')}</p>
            )}
            {items.length > 0 && (
              <ul className="max-h-[22rem] overflow-y-auto">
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
          </div>
          <Link
            to="/app/notifications"
            onClick={close}
            className="border-secondary text-brand-secondary hover:bg-primary_hover border-t px-4 py-3 text-center text-sm font-semibold"
          >
            {t('notifications.seeAll')}
          </Link>
        </div>
      )}
    </HeaderPopover>
  );
}
