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
    await ensureI18n(context.i18n, context.i18n.language as Lang, 'core', 'app');
    // Dynamic import keeps TanStack Query out of the public pages bundle.
    const { loadSession } = await import('../app/session');
    const me = await loadSession(location.href);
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
    <p role="status" className="container" style={{ paddingBlock: 'var(--space-7)' }}>
      {t('common.loading')}
    </p>
  );
}
