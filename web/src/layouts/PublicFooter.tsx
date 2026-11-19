import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { PublicSettings } from '../api/types';
import { Logo } from '../components/Logo';
import { PUBLIC_WRAP } from './publicStyles';

const footerLink =
  'text-ink underline underline-offset-4 outline-focus-ring hover:decoration-2 focus-visible:outline-2';

/** Lower bar with legal information built from the public settings. */
export function PublicFooter({ settings }: { settings: PublicSettings | null }) {
  const { t } = useTranslation();
  const name = settings?.association_name ?? t('common.appName');
  return (
    <footer className="mt-16" data-ui>
      <div
        className={`${PUBLIC_WRAP} flex flex-wrap justify-between gap-x-10 gap-y-6 border-paper-line border-t py-8 text-ink-muted text-xs`}
      >
        <div className="space-y-1">
          <Logo className="mb-4 block h-auto w-20 text-ink" />
          <p className="text-sm">{t('site.tagline')}</p>
          <p className="font-bold text-ink">{settings?.legal_name ?? name}</p>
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
        <nav aria-label={t('footer.label')} className="self-end">
          <ul className="flex flex-wrap gap-x-5 gap-y-2">
            <li>
              <Link to="/recruitment" className={footerLink}>
                {t('site.join')}
              </Link>
            </li>
            <li>
              <Link to="/legal-notice" className={footerLink}>
                {t('footer.legal')}
              </Link>
            </li>
            <li>
              <Link to="/privacy" className={footerLink}>
                {t('footer.privacy')}
              </Link>
            </li>
            {settings?.contact_email_image && (
              <li>
                <Link to="/" hash="contact" className={footerLink}>
                  {t('footer.contact')}
                </Link>
              </li>
            )}
          </ul>
        </nav>
        <p className="basis-full border-paper-line border-t pt-4">
          {t('footer.rights', { year: new Date().getFullYear(), name })}
        </p>
      </div>
    </footer>
  );
}
