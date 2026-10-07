import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { Logo } from '../components/Logo';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import styles from './Public.module.css';

export function PublicHeader() {
  const { t } = useTranslation();
  return (
    <header className={styles.header}>
      <div className={`container ${styles.headerInner}`}>
        <Link to="/" className={styles.brand} aria-label={t('nav.home')}>
          <Logo className={styles.logo} title={t('common.logoAlt')} />
        </Link>
        <nav aria-label={t('nav.label')} className={styles.nav}>
          <ul>
            <li>
              <Link to="/" activeOptions={{ exact: true }} activeProps={{ 'aria-current': 'page' }}>
                {t('nav.home')}
              </Link>
            </li>
            <li>
              <Link to="/evenements" activeProps={{ 'aria-current': 'page' }}>
                {t('nav.events')}
              </Link>
            </li>
            <li>
              <Link to="/" hash="contact">
                {t('nav.contact')}
              </Link>
            </li>
          </ul>
        </nav>
        <div className={styles.tools}>
          <LanguageSwitcher />
          <ThemeToggle />
          <Link to="/connexion" className={`button button-primary ${styles.login}`}>
            {t('nav.login')}
          </Link>
        </div>
      </div>
    </header>
  );
}
