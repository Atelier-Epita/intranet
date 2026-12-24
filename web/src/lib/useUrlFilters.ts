import { useNavigate, useRouter, useRouterState } from '@tanstack/react-router';
import { useCallback, useEffect, useState } from 'react';
import type { Sort } from '../components/data-table/DataTable';
import { useDebouncedValue } from './useDebouncedValue';

type Search = Record<string, unknown>;

const trimPath = (path: string) => path.replace(/(.)\/+$/, '$1');

/** Numbers and booleans are written as such: `year=2026` rather than `year=%222026%22`. */
function toParam(value: string): unknown {
  if (value === 'true' || value === 'false') return value === 'true';
  const n = Number(value);
  return value !== '' && String(n) === value && Number.isFinite(n) ? n : value;
}

/**
 * Search parameters of the page, and a function replacing some of them in place (`undefined`
 * removes one). The others, such as open overlays, are kept. While another page is loading, the
 * parameters stay those of this page, and changes are ignored.
 */
function useUrlParams() {
  const router = useRouter();
  const navigate = useNavigate();
  const location = useRouterState({ select: (s) => s.location });
  const [page, setPage] = useState({
    path: trimPath(location.pathname),
    search: location.search as Search,
  });
  if (trimPath(location.pathname) === page.path && location.search !== page.search) {
    setPage({ ...page, search: location.search as Search });
  }
  const update = useCallback(
    (patch: Search) => {
      // Read from the history, not from the last render: several changes can follow each other.
      const { pathname, search, hash } = router.history.location;
      if (trimPath(pathname) !== page.path) return;
      const next = Object.entries({ ...router.options.parseSearch(search), ...patch });
      const query = router.options.stringifySearch(
        Object.fromEntries(next.filter(([, v]) => v !== undefined)),
      );
      if (query === search) return;
      void navigate({ href: `${pathname}${query}${hash}`, replace: true, resetScroll: false });
    },
    [router, navigate, page.path],
  );
  return [page.search, update] as const;
}

/**
 * One list filter kept in the URL, so that a shared link or a reload brings it back. `fallback`
 * is the value without the parameter, which is then left out of the URL.
 */
export function useUrlFilter(key: string, fallback = '') {
  const [search, update] = useUrlParams();
  const raw = search[key];
  const value = raw === undefined || raw === null ? fallback : String(raw);
  const set = useCallback(
    (next: string) => update({ [key]: next === fallback ? undefined : toParam(next) }),
    [update, key, fallback],
  );
  return [value, set] as const;
}

/** A choice kept in the URL; one that is not offered to the user counts as `fallback`. */
export function useUrlChoice<T extends string>(key: string, choices: readonly T[], fallback: T) {
  const [value, set] = useUrlFilter(key, fallback);
  return [choices.find((c) => c === value) ?? fallback, set as (next: T) => void] as const;
}

/** An on / off filter kept in the URL (`<key>=true`). */
export function useUrlToggle(key: string) {
  const [value, set] = useUrlFilter(key);
  return [value === 'true', (on: boolean) => set(on ? 'true' : '')] as const;
}

/**
 * Several filters kept in the URL as one object, replaced as a whole. Only `keys` are read and
 * written; empty values are left out. `keys` must be a constant.
 */
export function useUrlFilters<T extends object>(keys: readonly (keyof T & string)[]) {
  const [search, update] = useUrlParams();
  const values = Object.fromEntries(
    keys
      .map((key) => [key, search[key]] as const)
      .filter(([, v]) => v !== undefined && v !== null && v !== '')
      .map(([key, v]) => [key, v === true ? v : String(v)]),
  ) as T;
  const set = useCallback(
    (next: T) =>
      update(
        Object.fromEntries(
          keys.map((key) => {
            const v = next[key];
            return [key, v ? toParam(String(v)) : undefined];
          }),
        ),
      ),
    [update, keys],
  );
  return [values, set] as const;
}

/**
 * Draft of a text committed once typing stops. A `value` changed from elsewhere (Back, reset)
 * replaces the draft; the one just committed does not, as typing may have gone on.
 */
export function useTextDraft(value: string, commit: (text: string) => void, minLength = 1) {
  const [text, setText] = useState(value);
  const [seen, setSeen] = useState(value);
  const [sent, setSent] = useState(value);
  const debounced = useDebouncedValue(text.trim());
  if (seen !== value) {
    setSeen(value);
    if (value !== sent) {
      setSent(value);
      setText(value);
    }
  }
  useEffect(() => {
    if (debounced !== text.trim()) return;
    const next = debounced.length >= minLength ? debounced : '';
    if (next === sent) return;
    setSent(next);
    commit(next);
  }, [debounced, text, sent, minLength, commit]);
  return [text, setText] as const;
}

const MIN_LENGTH = 2;

/** Search box of a list page: `q` follows the typed text, debounced, and is kept in the URL. */
export function useUrlSearch({ minLength = MIN_LENGTH } = {}) {
  const [value, setValue] = useUrlFilter('q');
  const [text, setText] = useTextDraft(value, setValue, minLength);
  return { text, setText, q: text.trim().length >= minLength ? value : '' };
}

/**
 * Order of a list, kept in the URL (`sort=name`, `sort=-date` for descending). `order` is the
 * value of the API parameter; `table` holds the properties of the `DataTable`.
 */
export function useUrlSort(fallback: string) {
  const [order, setOrder] = useUrlFilter('sort', fallback);
  const descending = order.startsWith('-');
  return {
    order,
    table: {
      sort: {
        column: descending ? order.slice(1) : order,
        direction: descending ? 'descending' : 'ascending',
      } satisfies Sort as Sort,
      onSortChange: ({ column, direction }: Sort) =>
        setOrder(direction === 'descending' ? `-${column}` : column),
    },
  };
}
