import { request } from './client';
import { publicApiUrl } from './config';
import type { AuthConfig, Me } from './types';

/** Browser-facing gateway URL (never the internal SSR one) for top-level navigations. */
function navigationUrl(path: string, redirect: string): string {
  const url = new URL(publicApiUrl() + path);
  url.searchParams.set('redirect', redirect);
  return url.toString();
}

/** URL starting the OIDC (Keycloak) login flow; the browser navigates to it. */
export function loginUrl(redirect = '/app'): string {
  return navigationUrl('/v1/auth/login', redirect);
}

export function getAuthConfig(signal?: AbortSignal): Promise<AuthConfig> {
  return request('/v1/auth/config', { signal });
}

export function devLogin(username: string, password: string): Promise<void> {
  return request('/v1/auth/dev-login', { method: 'POST', body: { username, password } });
}

export function logout(): Promise<void> {
  return request('/v1/auth/logout', { method: 'POST' });
}

export function getMe(signal?: AbortSignal): Promise<Me> {
  return request('/v1/auth/me', { signal });
}

/** URL of the passkey step-up flow; the gateway redirects back to `redirect` afterwards. */
export function stepUpUrl(redirect: string): string {
  return navigationUrl('/v1/auth/step-up', redirect);
}
