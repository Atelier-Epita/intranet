import { Link, Outlet } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';

const LINK =
  '-mb-px inline-flex min-h-11 shrink-0 items-center whitespace-nowrap border-transparent border-b-2 px-3 py-2 font-semibold text-quaternary text-sm outline-focus-ring hover:text-secondary focus-visible:outline-2 focus-visible:-outline-offset-2 aria-[current=page]:border-brand-500 aria-[current=page]:text-primary';

/** Sub-navigation of the devices module (machines, label queue). */
export function DevicesNav() {
  const { t } = useTranslation();
  return (
    <nav
      aria-label={t('devices.navLabel')}
      className="scrollbar-hide mb-4 flex gap-1 overflow-x-auto border-secondary border-b"
      data-ui
    >
      <Link
        to="/app/devices"
        activeOptions={{ exact: true, includeSearch: false }}
        activeProps={{ 'aria-current': 'page' }}
        className={LINK}
      >
        {t('devices.sections.list')}
      </Link>
      <Link to="/app/devices/labels" activeProps={{ 'aria-current': 'page' }} className={LINK}>
        {t('devices.sections.labels')}
      </Link>
    </nav>
  );
}

/** Devices module: the active list page (each page renders its header and sub-navigation). */
export function DevicesLayout() {
  return <Outlet />;
}
