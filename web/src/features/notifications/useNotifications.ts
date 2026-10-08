import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useRef } from 'react';
import { markAllRead, markRead, unreadCount } from '../../api/notifications';
import { notificationKeys, pollDelay } from './queries';

/**
 * Unread notification count, polled with a growing delay after failures and refreshed when the
 * window regains focus (TanStack Query pauses polling while the page is hidden). No browser push.
 */
export function useUnreadCount() {
  const failures = useRef(0);
  return useQuery({
    queryKey: notificationKeys.unread,
    queryFn: async ({ signal }) => {
      try {
        const res = await unreadCount(signal);
        failures.current = 0;
        return res.count;
      } catch (err) {
        failures.current += 1;
        throw err;
      }
    },
    retry: false,
    refetchOnWindowFocus: true,
    refetchInterval: () => pollDelay(failures.current),
  });
}

/** Read actions; every notification query is refreshed afterwards. */
export function useReadActions() {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: notificationKeys.all });
  const one = useMutation({ mutationFn: markRead, onSuccess: refresh });
  const all = useMutation({ mutationFn: markAllRead, onSuccess: refresh });
  return { markRead: one, markAllRead: all };
}
