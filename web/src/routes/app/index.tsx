import { createFileRoute } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { ComingSoon } from '../../components/ComingSoon';

export const Route = createFileRoute('/app/')({
  component: Dashboard,
});

function Dashboard() {
  const { t } = useTranslation();
  const { me } = Route.useRouteContext();
  return (
    <>
      <p className="muted">{t('app.welcome', { name: me.display_name })}</p>
      <ComingSoon title={t('app.modules.dashboard')} />
    </>
  );
}
