import { request } from './client';
import { publicApiUrl } from './config';
import type { AuthConfig, Me, StepUpChallenge, StepUpProof } from './types';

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

/** Starts a step-up: the second factors to choose from (409 `mfa_not_enrolled` without any). */
export function startStepUp(signal?: AbortSignal): Promise<StepUpChallenge> {
  return request('/v1/auth/step-up/challenge', { method: 'POST', signal });
}

/** Checks a second factor; the session is then stepped up and sensitive actions can be retried. */
export function verifyStepUp(proof: StepUpProof): Promise<void> {
  return request('/v1/auth/step-up/verify', { method: 'POST', body: proof });
}
