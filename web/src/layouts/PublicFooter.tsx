import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { PublicSettings } from '../api/types';

const footerLink =
  'text-neutral-200 underline-offset-4 outline-brand-500 hover:text-white hover:underline focus-visible:outline-2';

/** Lower bar with legal information built from the public settings. */
export function PublicFooter({ settings }: { settings: PublicSettings | null }) {
  const { t } = useTranslation();
  const name = settings?.association_name ?? t('common.appName');
  return (
    <footer className="mt-16 bg-neutral-950 text-neutral-300 text-sm" data-ui>
      <div className="mx-auto flex max-w-container flex-wrap justify-between gap-x-8 gap-y-4 px-4 py-8 sm:px-6 lg:px-8">
        <div className="space-y-1">
          <p className="font-semibold text-white">{settings?.legal_name ?? name}</p>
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
          <ul className="flex flex-wrap gap-x-5 gap-y-2">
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
            {settings?.contact_email && (
              <li>
                <a href={`mailto:${settings.contact_email}`} className={footerLink}>
                  {t('footer.contact')}
                </a>
              </li>
            )}
          </ul>
        </nav>
        <p className="basis-full border-neutral-700 border-t pt-4">
          {t('footer.rights', { year: new Date().getFullYear(), name })}
        </p>
      </div>
    </footer>
  );
}
