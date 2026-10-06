import { queryOptions } from '@tanstack/react-query';
import { redirect } from '@tanstack/react-router';
import { getMe } from '../api/auth';
import { ApiError } from '../api/client';
import type { Me } from '../api/types';
import { queryClient } from './queryClient';

export const meQuery = queryOptions({
  queryKey: ['auth', 'me'],
  queryFn: ({ signal }) => getMe(signal),
  staleTime: 5 * 60_000,
});

/** Loads the current user or redirects to the login page when the session is missing. */
export async function loadSession(returnTo: string): Promise<Me> {
  try {
    return await queryClient.ensureQueryData(meQuery);
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      throw redirect({ to: '/connexion', search: { redirect: returnTo } });
    }
    throw err;
  }
}
