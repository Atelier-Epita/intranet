import { http, request, type Signal } from './client';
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

export const getAuthConfig = (signal?: Signal) => http.get<AuthConfig>('/v1/auth/config', signal);

export const devLogin = (username: string, password: string) =>
  http.post<void>('/v1/auth/dev-login', { username, password });

/** Ends the session; the answer names the logout page of the identity provider, if there is one. */
export const logout = () => http.post<{ end_session_url?: string } | undefined>('/v1/auth/logout');

export const getMe = (signal?: Signal) => http.get<Me>('/v1/auth/me', signal);

/** Starts a step-up: the second factors to choose from (409 `mfa_not_enrolled` without any). */
export const startStepUp = (signal?: Signal) =>
  request<StepUpChallenge>('/v1/auth/step-up/challenge', { method: 'POST', signal });

/** Checks a second factor; the session is then stepped up and sensitive actions can be retried. */
export const verifyStepUp = (proof: StepUpProof) =>
  http.post<void>('/v1/auth/step-up/verify', proof);
