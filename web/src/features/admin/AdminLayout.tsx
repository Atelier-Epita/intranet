import { Link, Outlet } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { visibleSections } from './sections';

/** Administration menu (non-elevated permissions, no admin mode needed except API keys). */
export function AdminLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <div>
      <h1>{t('app.modules.admin')}</h1>
      <nav aria-label={t('admin.navLabel')} className="tabs">
        {visibleSections(can).map((s) => (
          <Link key={s.key} to={s.to} activeProps={{ 'aria-current': 'page' }} className="tab-link">
            {t(`admin.sections.${s.key}`)}
          </Link>
        ))}
      </nav>
      <Outlet />
    </div>
  );
}

/** Landing page listing the sections the user may open. */
export function AdminHome() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <ul>
      {visibleSections(can).map((s) => (
        <li key={s.key}>
          <Link to={s.to}>{t(`admin.sections.${s.key}`)}</Link> —{' '}
          <span className="muted">{t(`admin.descriptions.${s.key}`)}</span>
        </li>
      ))}
    </ul>
  );
}
