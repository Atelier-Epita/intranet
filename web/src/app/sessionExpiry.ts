/**
 * Sends the browser to the login page when an API call of the private app answers 401: the
 * session expired (idle timeout, or ended at Keycloak) while the page stayed open. The current
 * user query (`/v1/auth/me`) is left to `loadSession`, which redirects through the router.
 */
export function redirectOnSessionExpired(path: string): void {
  if (typeof window === 'undefined' || path === '/v1/auth/me') return;
  const { pathname, search, hash } = window.location;
  if (!pathname.startsWith('/app')) return;
  const login = new URL('/login', window.location.origin);
  login.searchParams.set('redirect', pathname + search + hash);
  window.location.assign(login.toString());
}
