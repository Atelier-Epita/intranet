import { logout } from '../api/auth';
import { ApiError } from '../api/client';
import { clearPrivateData } from './privateData';
import { queryClient } from './queryClient';

/** Top-level navigation, replaced in tests. */
export const browser = { assign: (url: string) => window.location.assign(url) };

/**
 * Logout page of the identity provider: HTTPS only. A site served over HTTP (development) also
 * accepts HTTP on its own host.
 */
export function endSessionUrl(value: unknown, page: Location | URL = window.location) {
  if (typeof value !== 'string' || !URL.canParse(value)) return undefined;
  const url = new URL(value);
  const local =
    page.protocol === 'http:' && url.protocol === 'http:' && url.hostname === page.hostname;
  return url.protocol === 'https:' || local ? url.href : undefined;
}

/**
 * Ends the session, forgets the data of the user, then leaves for the identity provider or calls
 * `goHome`. Throws when the server did not confirm: the session may still be open.
 */
export async function signOut(goHome: () => Promise<void>): Promise<void> {
  let next: string | undefined;
  try {
    next = endSessionUrl((await logout())?.end_session_url);
  } catch (err) {
    // 401: the session was already over.
    if (!(err instanceof ApiError && err.status === 401)) throw err;
  }
  clearPrivateData();
  queryClient.clear();
  if (next) browser.assign(next);
  else await goHome();
}
