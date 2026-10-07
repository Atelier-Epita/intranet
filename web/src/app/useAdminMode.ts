import { useRouter } from '@tanstack/react-router';
import { useCallback, useSyncExternalStore } from 'react';
import { isAdminMode, setAdminMode, subscribeAdminMode } from '../api/adminMode';
import { queryClient } from './queryClient';

/** Admin mode state; toggling it refetches every query since results depend on the header. */
export function useAdminMode(): [boolean, (value: boolean) => void] {
  const router = useRouter();
  const enabled = useSyncExternalStore(subscribeAdminMode, isAdminMode, () => false);
  const set = useCallback(
    (value: boolean) => {
      setAdminMode(value);
      void queryClient.invalidateQueries();
      void router.invalidate();
    },
    [router],
  );
  return [enabled, set];
}
