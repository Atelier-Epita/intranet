import { Link, Outlet } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { visibleFinanceSections } from './access';

const TAB =
  '-mb-px inline-flex min-h-11 shrink-0 items-center whitespace-nowrap border-transparent border-b-2 px-3 py-2 font-semibold text-quaternary text-sm outline-focus-ring hover:text-secondary focus-visible:outline-2 focus-visible:-outline-offset-2 aria-[current=page]:border-brand-500 aria-[current=page]:text-primary';

/** Finance hub: sub-navigation filtered by permissions, then the active section. */
export function FinanceLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <div className="flex min-w-0 flex-col" data-ui>
      <p className="mb-1 font-medium text-brand-secondary text-sm">{t('app.modules.finance')}</p>
      <nav
        aria-label={t('finance.navLabel')}
        className="scrollbar-hide mb-6 flex gap-1 overflow-x-auto border-secondary border-b"
      >
        {visibleFinanceSections(can).map((s) => (
          <Link
            key={s.key}
            to={s.to}
            activeOptions={{ exact: s.key === 'dashboard', includeSearch: false }}
            activeProps={{ 'aria-current': 'page' }}
            className={TAB}
          >
            {t(`finance.sections.${s.key}`)}
          </Link>
        ))}
      </nav>
      <Outlet />
    </div>
  );
}
