import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { redirectOnSessionExpired } from './sessionExpiry';

const assign = vi.fn();

function at(href: string): void {
  const url = new URL(href);
  vi.stubGlobal('location', {
    origin: url.origin,
    pathname: url.pathname,
    search: url.search,
    hash: url.hash,
    assign,
  });
}

beforeEach(() => assign.mockReset());
afterEach(() => vi.unstubAllGlobals());

describe('redirectOnSessionExpired', () => {
  it('sends the private app to the login page, back to the current page', () => {
    at('https://intranet.example.org/app/projects?tab=open#top');
    redirectOnSessionExpired('/v1/projects');
    expect(assign).toHaveBeenCalledWith(
      'https://intranet.example.org/login?redirect=%2Fapp%2Fprojects%3Ftab%3Dopen%23top',
    );
  });

  it('leaves the current user query to loadSession', () => {
    at('https://intranet.example.org/app');
    redirectOnSessionExpired('/v1/auth/me');
    expect(assign).not.toHaveBeenCalled();
  });

  it('ignores public pages', () => {
    at('https://intranet.example.org/login');
    redirectOnSessionExpired('/v1/auth/dev-login');
    expect(assign).not.toHaveBeenCalled();
  });
});
