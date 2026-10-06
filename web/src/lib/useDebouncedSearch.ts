import { useEffect, useRef, useState } from 'react';
import { isAbortError } from '../api/client';

export interface DebouncedSearchOptions {
  delay?: number;
  minLength?: number;
}

export interface DebouncedSearchState<T> {
  results: T[];
  loading: boolean;
  error: unknown;
}

type Fetcher<T> = (query: string, signal: AbortSignal) => Promise<T[]>;

/**
 * Search-as-you-type: waits `delay` ms after the last keystroke, ignores queries shorter
 * than `minLength` and aborts the in-flight request when the query changes.
 */
export function useDebouncedSearch<T>(
  query: string,
  fetcher: Fetcher<T>,
  { delay = 300, minLength = 2 }: DebouncedSearchOptions = {},
): DebouncedSearchState<T> {
  const [state, setState] = useState<DebouncedSearchState<T>>({
    results: [],
    loading: false,
    error: null,
  });
  const fetcherRef = useRef(fetcher);
  fetcherRef.current = fetcher;

  useEffect(() => {
    const q = query.trim();
    if (q.length < minLength) {
      setState({ results: [], loading: false, error: null });
      return;
    }
    const controller = new AbortController();
    setState((s) => ({ ...s, loading: true, error: null }));
    const timer = setTimeout(() => {
      fetcherRef.current(q, controller.signal).then(
        (results) => setState({ results, loading: false, error: null }),
        (error: unknown) => {
          if (!isAbortError(error)) setState({ results: [], loading: false, error });
        },
      );
    }, delay);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [query, delay, minLength]);

  return state;
}
