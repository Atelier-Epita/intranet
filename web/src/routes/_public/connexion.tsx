import { createFileRoute } from '@tanstack/react-router';
import { getAuthConfig } from '../../api/auth';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { safeRedirect } from '../../lib/redirect';
import { LoginPage } from '../../pages/LoginPage';

export const Route = createFileRoute('/_public/connexion')({
  head: pageHead('login'),
  validateSearch: (search: Record<string, unknown>): { redirect?: string } => ({
    redirect: search.redirect === undefined ? undefined : safeRedirect(search.redirect),
  }),
  loader: async ({ abortController }) => {
    try {
      return await getAuthConfig(loaderSignal(abortController));
    } catch {
      return { dev_login: false, oidc: true };
    }
  },
  component: Login,
});

function Login() {
  const config = Route.useLoaderData();
  const { redirect } = Route.useSearch();
  return <LoginPage config={config} redirect={redirect ?? '/app'} />;
}
