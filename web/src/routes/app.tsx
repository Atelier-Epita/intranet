import { createFileRoute } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { AppShell } from '../app/AppShell';
import { ErrorView } from '../components/StatusViews';
import { ensureI18n } from '../i18n/lazy';
import type { Lang } from '../lib/cookies';
import { createCan } from '../lib/permissions';

export const Route = createFileRoute('/app')({
  ssr: false,
  beforeLoad: async ({ location, context }) => {
    const [me] = await Promise.all([
      // Dynamic import keeps TanStack Query out of the public pages bundle.
      import('../app/session').then(({ loadSession }) => loadSession(location.href)),
      ensureI18n(context.i18n, context.i18n.language as Lang, 'core', 'app'),
    ]);
    return { me, can: createCan(me.permissions) };
  },
  head: () => ({ meta: [{ name: 'robots', content: 'noindex' }] }),
  pendingComponent: AppPending,
  errorComponent: ErrorView,
  component: AppLayout,
});

function AppLayout() {
  const { me, can } = Route.useRouteContext();
  return <AppShell me={me} can={can} />;
}

function AppPending() {
  const { t } = useTranslation();
  return (
    <p role="status" className="mx-auto w-full max-w-7xl px-4 py-12">
      {t('common.loading')}
    </p>
  );
}
