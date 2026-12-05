import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { PublicSettings } from '../api/types';
import { RouteModal } from '../components/overlay/RouteModal';
import { useRouteOverlay } from '../components/overlay/useRouteOverlay';
import { ContactPanel } from '../features/site/ContactPanel';
import { PUBLIC_WRAP } from './publicStyles';

const footerLink =
  'inline-flex min-h-8 cursor-pointer items-center text-ink underline underline-offset-4 outline-focus-ring hover:decoration-2 focus-visible:outline-2';

/** Lower bar: contact (URL-driven modal), legal pages and rights. */
export function PublicFooter({ settings }: { settings: PublicSettings | null }) {
  const { t } = useTranslation();
  const contact = useRouteOverlay('contact');
  const name = settings?.association_name ?? t('common.appName');
  return (
    <footer data-ui>
      <div
        className={`${PUBLIC_WRAP} flex flex-wrap items-center justify-between gap-x-8 gap-y-1 border-paper-line border-t py-2 text-ink-muted text-xs`}
      >
        <nav aria-label={t('footer.label')}>
          <ul className="flex flex-wrap gap-x-5">
            <li>
              <button type="button" className={footerLink} onClick={() => contact.open()}>
                {t('footer.contact')}
              </button>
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
          </ul>
        </nav>
        <p>{t('footer.rights', { year: new Date().getFullYear(), name })}</p>
      </div>
      <RouteModal name="contact" title={t('home.contactTitle')}>
        <ContactPanel settings={settings} />
      </RouteModal>
    </footer>
  );
}
