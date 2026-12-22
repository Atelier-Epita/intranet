import { createFileRoute } from '@tanstack/react-router';
import { NotificationsPage } from '../../features/notifications/NotificationsPage';
import { memberHead } from '../../lib/head';

export const Route = createFileRoute('/app/notifications')({
  head: memberHead('notifications.page.title'),
  component: NotificationsPage,
});
