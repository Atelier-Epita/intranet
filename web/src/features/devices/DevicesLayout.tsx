import { Link, Outlet } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';

/** Devices hub: title, sub-navigation and the active page. */
export function DevicesLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <div>
      <h1>{t('app.modules.devices')}</h1>
      <nav aria-label={t('devices.navLabel')} className="tabs">
        <Link
          to="/app/devices"
          activeOptions={{ exact: true }}
          activeProps={{ 'aria-current': 'page' }}
          className="tab-link"
        >
          {t('devices.sections.list')}
        </Link>
        <Link
          to="/app/devices/labels"
          activeProps={{ 'aria-current': 'page' }}
          className="tab-link"
        >
          {t('devices.sections.labels')}
        </Link>
        {can(Permissions.devicesCreate) && (
          <Link to="/app/devices/new" activeProps={{ 'aria-current': 'page' }} className="tab-link">
            {t('devices.sections.new')}
          </Link>
        )}
      </nav>
      <Outlet />
    </div>
  );
}
