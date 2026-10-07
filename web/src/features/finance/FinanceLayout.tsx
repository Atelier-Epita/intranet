import { Link, Outlet } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { visibleFinanceSections } from './access';

/** Finance hub: title, sub-navigation filtered by permissions and the active section. */
export function FinanceLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <div>
      <h1>{t('app.modules.finance')}</h1>
      <nav aria-label={t('finance.navLabel')} className="tabs">
        {visibleFinanceSections(can).map((s) => (
          <Link
            key={s.key}
            to={s.to}
            activeOptions={{ exact: s.key === 'dashboard' }}
            activeProps={{ 'aria-current': 'page' }}
            className="tab-link"
          >
            {t(`finance.sections.${s.key}`)}
          </Link>
        ))}
      </nav>
      <Outlet />
    </div>
  );
}
