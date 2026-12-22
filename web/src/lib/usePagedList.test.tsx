import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import { usePagedList } from './usePagedList';

it('pages through a list, starts again on new filters and can omit the limit', async () => {
  const client = new QueryClient();
  const fetch = vi.fn(async () => ({ items: ['x'], next_cursor: 'c2' }));
  const { result, rerender } = renderHook(
    ({ q, limit }: { q: string; limit?: number | null }) =>
      usePagedList(['list'], { q }, fetch, { limit }),
    {
      initialProps: { q: 'a' } as { q: string; limit?: number | null },
      wrapper: ({ children }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    },
  );
  const signal = expect.any(AbortSignal);
  await waitFor(() => expect(result.current.pagination.hasNext).toBe(true));
  expect(fetch).toHaveBeenLastCalledWith({ q: 'a', cursor: undefined, limit: 25 }, signal);
  act(() => result.current.pagination.onNext());
  await waitFor(() =>
    expect(fetch).toHaveBeenLastCalledWith({ q: 'a', cursor: 'c2', limit: 25 }, signal),
  );
  rerender({ q: 'b', limit: null });
  await waitFor(() =>
    expect(fetch).toHaveBeenLastCalledWith({ q: 'b', cursor: undefined, limit: undefined }, signal),
  );
  expect(result.current.pagination.page).toBe(1);
});
