import { useCallback, useState } from 'react';

const PREFIX = 'atelier.width.';

function read(key: string): number | undefined {
  try {
    const value = Number.parseFloat(localStorage.getItem(PREFIX + key) ?? '');
    return Number.isFinite(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

/** Width in rem chosen by the user on this device; undefined means the default one. */
export function useStoredWidth(key: string) {
  const [width, setWidth] = useState(() => read(key));
  const store = useCallback(
    (next: number | undefined) => {
      setWidth(next);
      try {
        if (next === undefined) localStorage.removeItem(PREFIX + key);
        else localStorage.setItem(PREFIX + key, String(next));
      } catch {
        // Storage blocked or full: the width lasts until the page is left.
      }
    },
    [key],
  );
  return [width, store] as const;
}
