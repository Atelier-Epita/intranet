import { useNavigate, useRouter, useRouterState } from '@tanstack/react-router';
import { useCallback } from 'react';

/**
 * Reads one search parameter of the current URL and replaces it in place (other parameters,
 * such as open overlays, are kept). `set(undefined)` removes it.
 */
export function useSearchParam(key: string) {
  const router = useRouter();
  const navigate = useNavigate();
  const location = useRouterState({ select: (s) => s.location });
  const search = location.search as Record<string, unknown>;
  const raw = search[key];
  const value = raw === undefined || raw === null || raw === '' ? undefined : String(raw);

  const set = useCallback(
    (next: string | undefined) => {
      const merged: Record<string, unknown> = { ...search, [key]: next };
      const clean = Object.fromEntries(Object.entries(merged).filter(([, v]) => v !== undefined));
      void navigate({
        href: `${location.pathname}${router.options.stringifySearch(clean)}`,
        replace: true,
      });
    },
    [search, key, location.pathname, router, navigate],
  );

  return [value, set] as const;
}
