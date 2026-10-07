import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { PublicSettings } from '../api/types';
import styles from './Public.module.css';

/** Lower bar with legal information built from the public settings. */
export function PublicFooter({ settings }: { settings: PublicSettings | null }) {
  const { t } = useTranslation();
  const name = settings?.association_name ?? t('common.appName');
  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.footerInner}`}>
        <div className={styles.legal}>
          <p className={styles.footerName}>{settings?.legal_name ?? name}</p>
          {settings ? (
            <>
              <p>{settings.address}</p>
              <p>
                {t('legal.rna')} {settings.rna} · {t('legal.siret')} {settings.siret}
              </p>
            </>
          ) : (
            <p>{t('common.unavailable')}</p>
          )}
        </div>
        <nav aria-label={t('footer.label')}>
          <ul className={styles.footerLinks}>
            <li>
              <Link to="/mentions-legales">{t('footer.legal')}</Link>
            </li>
            <li>
              <Link to="/confidentialite">{t('footer.privacy')}</Link>
            </li>
            {settings?.contact_email && (
              <li>
                <a href={`mailto:${settings.contact_email}`}>{t('footer.contact')}</a>
              </li>
            )}
          </ul>
        </nav>
        <p className={styles.copyright}>
          {t('footer.rights', { year: new Date().getFullYear(), name })}
        </p>
      </div>
    </footer>
  );
}
