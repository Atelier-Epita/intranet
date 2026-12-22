import { useSyncExternalStore } from 'react';

/** Below Tailwind's `sm` breakpoint. */
const QUERY = '(max-width: 639.98px)';

const media = () => window.matchMedia?.(QUERY);

function subscribe(onChange: () => void) {
  const query = media();
  query?.addEventListener('change', onChange);
  return () => query?.removeEventListener('change', onChange);
}

/** True on phone-sized screens, for layouts CSS alone cannot switch; false on the server. */
export function usePhone(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => media()?.matches ?? false,
    () => false,
  );
}
