import { useNavigate, useRouter, useRouterState } from '@tanstack/react-router';
import { useCallback, useMemo } from 'react';

/** Search parameter holding the open overlay: `modal` (centered dialog) or `panel` (slide-out). */
export type OverlayParam = 'modal' | 'panel';

export interface RouteOverlayOptions {
  /** Search parameter naming the overlay (default `modal`). */
  param?: OverlayParam;
  /** Extra search keys owned by the overlay, removed on close (`id` always is). */
  keys?: readonly string[];
}

export interface RouteOverlay {
  /** True when `?<param>=<name>` is in the URL. */
  isOpen: boolean;
  /** Value of the `id` search parameter, if any. */
  id: string | undefined;
  /** Reads another search parameter as a string. */
  get: (key: string) => string | undefined;
  /** Opens the overlay (pushes a history entry so Back closes it). */
  open: (params?: Record<string, string | undefined>) => void;
  /** Closes the overlay: goes back when opened in-app, otherwise removes the parameters. */
  close: () => void;
  /** Convenience for React Aria `onOpenChange`. */
  onOpenChange: (open: boolean) => void;
}

/** History index of the entry each overlay param was pushed at (in-app openings only). */
const pushedAt = new Map<OverlayParam, number>();

function historyIndex(state: unknown): number {
  const index = (state as { __TSR_index?: unknown } | undefined)?.__TSR_index;
  return typeof index === 'number' ? index : -1;
}

function asString(value: unknown): string | undefined {
  if (value === undefined || value === null || value === '') return undefined;
  return typeof value === 'string' ? value : String(value);
}

/**
 * URL-driven overlay state: `?modal=member&id=01J…` opens the "member" modal. Deep-linkable,
 * survives reloads and closes with the browser Back button. Other search params are preserved.
 */
export function useRouteOverlay(name: string, options: RouteOverlayOptions = {}): RouteOverlay {
  const param = options.param ?? 'modal';
  const keys = options.keys;
  const router = useRouter();
  const navigate = useNavigate();
  const location = useRouterState({ select: (s) => s.location });
  const search = location.search as Record<string, unknown>;
  const isOpen = search[param] === name;

  const hrefWith = useCallback(
    (next: Record<string, unknown>) => {
      const clean = Object.fromEntries(Object.entries(next).filter(([, v]) => v !== undefined));
      return `${location.pathname}${router.options.stringifySearch(clean)}${location.hash ? `#${location.hash}` : ''}`;
    },
    [location.pathname, location.hash, router],
  );

  const open = useCallback(
    (params: Record<string, string | undefined> = {}) => {
      pushedAt.set(param, historyIndex(router.history.location.state) + 1);
      void navigate({ href: hrefWith({ ...search, [param]: name, ...params }) });
    },
    [param, name, router, navigate, hrefWith, search],
  );

  const close = useCallback(() => {
    if (pushedAt.get(param) === historyIndex(router.history.location.state)) {
      pushedAt.delete(param);
      router.history.back();
      return;
    }
    const next = { ...search };
    for (const key of [param, 'id', ...(keys ?? [])]) delete next[key];
    void navigate({ href: hrefWith(next), replace: true });
  }, [param, keys, router, navigate, hrefWith, search]);

  return useMemo(
    () => ({
      isOpen,
      id: isOpen ? asString(search.id) : undefined,
      get: (key: string) => asString(search[key]),
      open,
      close,
      onOpenChange: (next: boolean) => {
        if (!next && isOpen) close();
      },
    }),
    [isOpen, search, open, close],
  );
}
