import { act, renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useCursorPagination } from './useCursorPagination';
import { useDebouncedValue } from './useDebouncedValue';

describe('useDebouncedValue', () => {
  it('updates after the delay only', () => {
    vi.useFakeTimers();
    const { result, rerender } = renderHook(({ v }) => useDebouncedValue(v, 300), {
      initialProps: { v: 'a' },
    });
    rerender({ v: 'ab' });
    act(() => vi.advanceTimersByTime(299));
    expect(result.current).toBe('a');
    act(() => vi.advanceTimersByTime(1));
    expect(result.current).toBe('ab');
  });
});

describe('useCursorPagination', () => {
  it('moves forward and back and resets with the key', () => {
    const { result, rerender } = renderHook(({ k }) => useCursorPagination(k), {
      initialProps: { k: 'a' },
    });
    expect(result.current.props(undefined)).toMatchObject({
      hasPrevious: false,
      hasNext: false,
      page: 1,
    });
    act(() => result.current.props('c1').onNext());
    expect(result.current.cursor).toBe('c1');
    act(() => result.current.props('c2').onNext());
    expect(result.current.props(undefined)).toMatchObject({ hasPrevious: true, page: 3 });
    act(() => result.current.props(undefined).onNext());
    expect(result.current.cursor).toBe('c2');
    act(() => result.current.props(undefined).onPrevious());
    expect(result.current.cursor).toBe('c1');
    rerender({ k: 'b' });
    expect(result.current.cursor).toBeUndefined();
  });
});
