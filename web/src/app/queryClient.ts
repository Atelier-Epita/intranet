import { QueryClient } from '@tanstack/react-query';
import { ApiError, setUnauthorizedHandler } from '../api/client';
import { redirectOnSessionExpired } from './sessionExpiry';

/** Retries server and network errors twice; never retries client (4xx) errors. */
export function shouldRetry(count: number, err: unknown): boolean {
  return !(err instanceof ApiError && err.status >= 400 && err.status < 500) && count < 2;
}

setUnauthorizedHandler(redirectOnSessionExpired);

/** Browser-only query client of the private app (the `/app` tree is never server rendered). */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: shouldRetry,
    },
  },
});
