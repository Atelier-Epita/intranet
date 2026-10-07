import { QueryClientProvider } from '@tanstack/react-query';
import { Link, Outlet } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Me } from '../api/types';
import { Logo } from '../components/Logo';
import styles from './AppShell.module.css';
import { NotificationBell } from './NotificationBell';
import { queryClient } from './queryClient';
import { SearchBar } from './SearchBar';
import { SessionProvider } from './SessionContext';
import { SideNav } from './SideNav';
import { UserMenu } from './UserMenu';
import { useAdminMode } from './useAdminMode';

const NAV_ID = 'app-sidenav';

/** Private application layout: top bar, side navigation and module outlet. */
export function AppShell({ me, can }: { me: Me; can: (p?: string) => boolean }) {
  const { t } = useTranslation();
  const [navOpen, setNavOpen] = useState(false);
  const [adminMode] = useAdminMode();

  return (
    <QueryClientProvider client={queryClient}>
      <div className={styles.shell} data-admin={adminMode}>
        <header className={styles.topbar}>
          <button
            type="button"
            className={`${styles.iconButton} ${styles.navToggle}`}
            aria-expanded={navOpen}
            aria-controls={NAV_ID}
            onClick={() => setNavOpen((o) => !o)}
          >
            <span aria-hidden="true">☰</span>
            <span className="visually-hidden">{t('common.openMenu')}</span>
          </button>
          <Link to="/app" className={styles.brand} aria-label={t('app.modules.dashboard')}>
            <Logo className={styles.logo} title={t('common.logoAlt')} />
          </Link>
          <SearchBar />
          <div className={styles.actions}>
            <NotificationBell />
            <UserMenu me={me} />
          </div>
        </header>
        {adminMode && (
          <p className={styles.adminBanner} role="status">
            {t('user.adminModeOn')}
          </p>
        )}
        <div className={styles.body}>
          <SideNav can={can} id={NAV_ID} open={navOpen} onNavigate={() => setNavOpen(false)} />
          <main id="main" tabIndex={-1} className={styles.main}>
            <SessionProvider value={{ me, can }}>
              <Outlet />
            </SessionProvider>
          </main>
        </div>
      </div>
    </QueryClientProvider>
  );
}
