import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useDebouncedSearch } from './useDebouncedSearch';

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

function setup(fetcher: (q: string, s: AbortSignal) => Promise<string[]>, initial = '') {
  return renderHook(({ q }) => useDebouncedSearch(q, fetcher), { initialProps: { q: initial } });
}

describe('useDebouncedSearch', () => {
  it('ignores queries shorter than 2 characters', async () => {
    const fetcher = vi.fn(async () => ['x']);
    const { result } = setup(fetcher, 'a');
    await act(() => vi.advanceTimersByTimeAsync(1000));
    expect(fetcher).not.toHaveBeenCalled();
    expect(result.current).toEqual({ results: [], loading: false, error: null });
  });

  it('waits 300 ms after the last change', async () => {
    const fetcher = vi.fn(async (q: string) => [q]);
    const { result, rerender } = setup(fetcher, 'ab');
    expect(result.current.loading).toBe(true);
    await act(() => vi.advanceTimersByTimeAsync(200));
    rerender({ q: 'abc' });
    await act(() => vi.advanceTimersByTimeAsync(299));
    expect(fetcher).not.toHaveBeenCalled();
    await act(() => vi.advanceTimersByTimeAsync(1));
    expect(fetcher).toHaveBeenCalledTimes(1);
    expect(fetcher).toHaveBeenCalledWith('abc', expect.any(AbortSignal));
    expect(result.current).toEqual({ results: ['abc'], loading: false, error: null });
  });

  it('aborts the in-flight request when the query changes', async () => {
    const signals: AbortSignal[] = [];
    const fetcher = vi.fn(
      (q: string, signal: AbortSignal) =>
        new Promise<string[]>((resolve, reject) => {
          signals.push(signal);
          signal.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
          if (q === 'second') resolve([q]);
        }),
    );
    const { result, rerender } = setup(fetcher, 'first');
    await act(() => vi.advanceTimersByTimeAsync(300));
    rerender({ q: 'second' });
    expect(signals[0]?.aborted).toBe(true);
    await act(() => vi.advanceTimersByTimeAsync(300));
    expect(result.current.results).toEqual(['second']);
    expect(result.current.error).toBeNull();
  });

  it('exposes errors and clears results', async () => {
    const boom = new Error('down');
    const { result } = setup(
      vi.fn(async () => Promise.reject(boom)),
      'query',
    );
    await act(() => vi.advanceTimersByTimeAsync(300));
    expect(result.current).toEqual({ results: [], loading: false, error: boom });
  });

  it('trims whitespace before searching', async () => {
    const fetcher = vi.fn(async (q: string) => [q]);
    setup(fetcher, '  ab  ');
    await act(() => vi.advanceTimersByTimeAsync(300));
    expect(fetcher).toHaveBeenCalledWith('ab', expect.any(AbortSignal));
  });
});
