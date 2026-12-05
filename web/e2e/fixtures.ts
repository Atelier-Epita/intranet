import type { Page } from '@playwright/test';

type Handler = unknown | ((url: URL) => unknown);

export interface MockOptions {
  permissions?: string[];
  routes?: Record<string, Handler>;
  /** Enables the dev login form; otherwise the login route redirects to the OIDC gateway. */
  devLogin?: boolean;
}

/** Answers every API call; `permissions` signs Camille in, omitting it means no session. */
export async function mockApi(
  page: Page,
  { permissions, routes = {}, devLogin = false }: MockOptions = {},
) {
  const requests: URL[] = [];
  await page.route('**/v1/**', async (route) => {
    const url = new URL(route.request().url());
    requests.push(url);
    if (url.pathname === '/v1/auth/me') {
      if (!permissions)
        return route.fulfill({
          status: 401,
          contentType: 'application/problem+json',
          json: {
            type: 'about:blank',
            title: 'unauthenticated',
            status: 401,
            code: 'unauthenticated',
          },
        });
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          email: '',
          locale: 'fr',
          can_admin_mode: false,
          permissions,
        },
      });
    }
    if (url.pathname === '/v1/auth/config')
      return route.fulfill({ json: { dev_login: devLogin, oidc: true } });
    if (url.pathname === '/v1/notifications/unread-count')
      return route.fulfill({ json: { count: 0 } });
    const handler = routes[url.pathname];
    return route.fulfill({
      json: typeof handler === 'function' ? handler(url) : (handler ?? { items: [] }),
    });
  });
  return requests;
}
