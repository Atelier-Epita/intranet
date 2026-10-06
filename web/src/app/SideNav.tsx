import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import styles from './AppShell.module.css';
import { visibleNavItems } from './nav';

/** Module navigation filtered by the user's permissions. */
interface SideNavProps {
  can: (permission?: string) => boolean;
  id: string;
  open: boolean;
  onNavigate: () => void;
}

export function SideNav({ can, id, open, onNavigate }: SideNavProps) {
  const { t } = useTranslation();
  return (
    <nav id={id} aria-label={t('app.navLabel')} className={styles.sidenav} data-open={open}>
      <ul>
        {visibleNavItems(can).map((item) => (
          <li key={item.key}>
            <Link
              to={item.to}
              activeOptions={{ exact: item.to === '/app' }}
              activeProps={{ 'aria-current': 'page' }}
              onClick={onNavigate}
            >
              {t(`app.modules.${item.key}`)}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
