import { Link, useNavigate } from '@tanstack/react-router';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { setAdminMode } from '../api/adminMode';
import { logout } from '../api/auth';
import type { Me } from '../api/types';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import styles from './AppShell.module.css';
import { queryClient } from './queryClient';
import { useAdminMode } from './useAdminMode';
import { usePopover } from './usePopover';

/** User menu: profile link, language, theme, admin mode (when allowed) and logout. */
export function UserMenu({ me }: { me: Me }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { open, toggle, ref } = usePopover<HTMLDivElement>();
  const [adminMode, setAdmin] = useAdminMode();
  const panelId = useId();
  const adminId = useId();

  async function onLogout() {
    try {
      await logout();
    } catch {
      // The session cookie is cleared server side; ignore network failures here.
    }
    setAdminMode(false);
    queryClient.clear();
    await navigate({ to: '/' });
  }

  return (
    <div className={styles.popover} ref={ref}>
      <button
        type="button"
        className={styles.iconButton}
        aria-expanded={open}
        aria-controls={panelId}
        onClick={toggle}
      >
        {me.avatar_url ? (
          <img className={styles.avatar} src={me.avatar_url} alt="" width={28} height={28} />
        ) : (
          <span className={styles.avatar} aria-hidden="true">
            {me.display_name.slice(0, 1).toUpperCase()}
          </span>
        )}
        <span className={styles.userName}>{me.display_name}</span>
        <span className="visually-hidden">{t('user.menu')}</span>
      </button>
      <div id={panelId} className={styles.panel} hidden={!open}>
        <p className={styles.panelHeader}>
          <strong>{me.display_name}</strong>
          <br />
          <span className="muted">{me.email}</span>
        </p>
        <p>
          <Link to="/app/profile" onClick={toggle}>
            {t('user.profile')}
          </Link>
        </p>
        <div className={styles.panelRow}>
          <span>{t('prefs.language')}</span>
          <LanguageSwitcher />
        </div>
        <div className={styles.panelRow}>
          <span>{t('prefs.darkTheme')}</span>
          <ThemeToggle />
        </div>
        {me.can_admin_mode && (
          <div className={styles.panelRow}>
            <label htmlFor={adminId}>{t('user.adminMode')}</label>
            <input
              id={adminId}
              type="checkbox"
              role="switch"
              aria-checked={adminMode}
              className={styles.switch}
              checked={adminMode}
              onChange={(e) => setAdmin(e.target.checked)}
            />
          </div>
        )}
        <button type="button" className={`button ${styles.logout}`} onClick={onLogout}>
          {t('user.logout')}
        </button>
      </div>
    </div>
  );
}
