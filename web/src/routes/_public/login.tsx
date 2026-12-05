import { createFileRoute, redirect as redirectTo } from '@tanstack/react-router';
import { getAuthConfig, loginUrl } from '../../api/auth';
import type { AuthConfig } from '../../api/types';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { safeRedirect } from '../../lib/redirect';
import { LoginPage } from '../../pages/LoginPage';

export const Route = createFileRoute('/_public/login')({
  head: pageHead('login'),
  validateSearch: (search: Record<string, unknown>): { redirect?: string } => ({
    redirect: search.redirect === undefined ? undefined : safeRedirect(search.redirect),
  }),
  loader: async ({ abortController, location }) => {
    let config: AuthConfig;
    try {
      config = await getAuthConfig(loaderSignal(abortController));
    } catch {
      config = { dev_login: false, oidc: true };
    }
    if (!config.dev_login) {
      const { redirect } = location.search as { redirect?: string };
      throw redirectTo({ href: loginUrl(redirect ?? '/app') });
    }
    return config;
  },
  component: Login,
});

function Login() {
  const config = Route.useLoaderData();
  const { redirect } = Route.useSearch();
  return <LoginPage config={config} redirect={redirect ?? '/app'} />;
}
