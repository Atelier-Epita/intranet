import { describe, expect, it, vi } from 'vitest';
import { expectRequests } from '../test/endpoints';
import * as auth from './auth';
import { getPublicEvent, getPublicSettings, listPublicEvents } from './public';
import { search } from './search';
import { createShortLink, getShortLink } from './shortlinks';

describe('endpoints', () => {
  it('calls the public, session, search and short link endpoints', () =>
    expectRequests([
      [() => getPublicSettings(), 'GET /v1/public/settings'],
      [
        () => listPublicEvents({ from: 'A', to: 'B', limit: 5, cursor: 'c1' }),
        'GET /v1/public/events',
        undefined,
        { from: 'A', to: 'B', limit: '5', cursor: 'c1' },
      ],
      [() => getPublicEvent('e/1'), 'GET /v1/public/events/e%2F1'],
      [() => auth.getAuthConfig(), 'GET /v1/auth/config'],
      [() => auth.getMe(), 'GET /v1/auth/me'],
      [() => auth.devLogin('u', 'p'), 'POST /v1/auth/dev-login', { username: 'u', password: 'p' }],
      [() => auth.logout(), 'POST /v1/auth/logout'],
      [() => auth.startStepUp(), 'POST /v1/auth/step-up/challenge'],
      [
        () => auth.verifyStepUp({ kind: 'totp', code: '123456' }),
        'POST /v1/auth/step-up/verify',
        { kind: 'totp', code: '123456' },
      ],
      [() => search('vis'), 'GET /v1/search', undefined, { q: 'vis' }],
      [
        () => createShortLink('/app/search?q=dupont'),
        'POST /v1/shortlinks',
        { path: '/app/search?q=dupont' },
      ],
      [() => getShortLink('aZ3_-9'), 'GET /v1/shortlinks/aZ3_-9'],
    ]));

  it('login uses the browser-facing API URL', () => {
    expect(auth.loginUrl()).toBe('http://localhost:8080/v1/auth/login?redirect=%2Fapp');
    vi.stubEnv('VITE_API_URL', 'http://vm.example:8080/');
    vi.stubEnv('API_INTERNAL_URL', 'http://gateway:8080');
    expect(auth.loginUrl('/app/members')).toBe(
      'http://vm.example:8080/v1/auth/login?redirect=%2Fapp%2Fmembers',
    );
  });
});
