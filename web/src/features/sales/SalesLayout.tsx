import { Link, Outlet } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { SALES_SECTIONS } from './access';

const TAB =
  '-mb-px inline-flex min-h-11 shrink-0 items-center whitespace-nowrap border-transparent border-b-2 px-3 py-2 font-semibold text-quaternary text-sm outline-focus-ring hover:text-secondary focus-visible:outline-2 focus-visible:-outline-offset-2 aria-[current=page]:border-brand-500 aria-[current=page]:text-primary';

/** Sales hub: sub-navigation (catalogue sections), then the active section. */
export function SalesLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <div className="flex min-w-0 flex-col" data-ui>
      <p className="mb-1 font-medium text-brand-secondary text-sm">{t('app.modules.sales')}</p>
      <nav
        aria-label={t('sales.navLabel')}
        className="scrollbar-hide mb-6 flex gap-1 overflow-x-auto border-secondary border-b"
      >
        {SALES_SECTIONS.filter((s) => can(s.permission)).map((s) => (
          <Link
            key={s.key}
            to={s.to}
            activeOptions={{ exact: true, includeSearch: false }}
            activeProps={{ 'aria-current': 'page' }}
            className={TAB}
          >
            {t(`sales.sections.${s.key}`)}
          </Link>
        ))}
      </nav>
      <Outlet />
    </div>
  );
}
