import { act, renderHook, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { listPublicEvents } from '../../../api/public';
import type { PublicEvent } from '../../../api/types';
import { usePublicCalendar } from './usePublicCalendar';

vi.mock('../../../api/public', () => ({ listPublicEvents: vi.fn() }));
const list = vi.mocked(listPublicEvents);
const event: PublicEvent = {
  id: 'public',
  title: 'Atelier de nuit',
  description: '',
  starts_at: '2026-10-08T01:00:00+02:00',
  ends_at: '2026-10-08T02:00:00+02:00',
  all_day: false,
  site_id: 'paris',
  location: '',
  external_guests_allowed: true,
};
const seed = { days: ['2026-10-08'], events: [event], error: false };
const range = { from: '2026-10-07T22:00:00Z', to: '2026-10-08T22:00:00Z' };

afterEach(() => vi.resetAllMocks());

describe('public calendar data', () => {
  it('reuses SSR data, then appends remaining cursor pages', async () => {
    list.mockResolvedValueOnce({ items: [{ ...event, id: 'second' }], next_cursor: 'last' });
    list.mockResolvedValueOnce({ items: [{ ...event, id: 'third' }] });
    const { result } = renderHook(() => usePublicCalendar({ ...seed, nextCursor: 'next' }));
    act(() => result.current.setRange(range));
    await waitFor(() => expect(result.current.events).toHaveLength(3));
    expect(list.mock.calls.map(([query]) => query.cursor)).toEqual(['next', 'last']);
    expect(result.current.loading).toBe(false);
  });

  it('does not refetch a complete initial window', () => {
    const { result } = renderHook(() => usePublicCalendar(seed));
    act(() => result.current.setRange(range));
    expect(result.current.events).toEqual([event]);
    expect(list).not.toHaveBeenCalled();
  });

  it('aborts obsolete windows and ignores their late responses', async () => {
    let complete: (page: { items: PublicEvent[] }) => void = () => {};
    list.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          complete = resolve;
        }),
    );
    list.mockResolvedValueOnce({ items: [{ ...event, id: 'current' }] });
    const { result } = renderHook(() => usePublicCalendar(seed));
    act(() =>
      result.current.setRange({ from: '2026-10-10T00:00:00Z', to: '2026-10-11T00:00:00Z' }),
    );
    act(() =>
      result.current.setRange({ from: '2026-10-12T00:00:00Z', to: '2026-10-13T00:00:00Z' }),
    );
    await waitFor(() => expect(result.current.events[0]?.id).toBe('current'));
    expect(list.mock.calls[0]?.[1]?.aborted).toBe(true);
    await act(async () => complete({ items: [event] }));
    expect(result.current.events[0]?.id).toBe('current');
  });

  it('can recover from an initial API failure', async () => {
    list.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ items: [event] });
    const { result } = renderHook(() => usePublicCalendar({ ...seed, error: true }));
    act(() => result.current.setRange(range));
    await waitFor(() => expect(result.current.error).toBe(true));
    act(() => result.current.retry());
    await waitFor(() => expect(result.current.events).toEqual([event]));
    expect(result.current.error).toBe(false);
  });
});
