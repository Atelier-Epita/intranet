import { Link } from '@tanstack/react-router';
import { Calendar, HomeLine, LogIn01, Mail01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { Logo } from '../components/Logo';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';

const navLink =
  'inline-flex min-h-10 items-center gap-2 whitespace-nowrap border-transparent border-b-2 px-1 font-semibold text-neutral-200 text-sm outline-brand-500 hover:border-brand-500 hover:text-white focus-visible:outline-2 aria-[current=page]:border-brand-500 aria-[current=page]:text-white';

/** Public header (SSR): logo, navigation, language, theme and login. Wraps on narrow screens. */
export function PublicHeader() {
  const { t } = useTranslation();
  return (
    <header className="border-brand-500 border-b-4 bg-neutral-950 text-white" data-ui>
      <div className="mx-auto flex max-w-container flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3 sm:px-6 lg:px-8">
        <Link
          to="/"
          className="inline-flex shrink-0 text-brand-500 outline-brand-500 focus-visible:outline-2"
          aria-label={t('nav.home')}
        >
          <Logo className="block h-auto w-28 max-w-full" title={t('common.logoAlt')} />
        </Link>
        <div className="ml-auto flex items-center gap-2 sm:order-last">
          <LanguageSwitcher />
          <ThemeToggle />
          <Link
            to="/login"
            className="inline-flex h-9 items-center gap-2 rounded-lg bg-brand-500 px-3.5 font-semibold text-black text-sm shadow-xs outline-brand-500 outline-offset-2 hover:bg-brand-400 focus-visible:outline-2"
          >
            <LogIn01 className="size-4" aria-hidden="true" />
            {t('nav.login')}
          </Link>
        </div>
        <nav aria-label={t('nav.label')} className="w-full overflow-x-auto sm:w-auto">
          <ul className="flex gap-4">
            <li>
              <Link
                to="/"
                activeOptions={{ exact: true }}
                activeProps={{ 'aria-current': 'page' }}
                className={navLink}
              >
                <HomeLine className="size-4" aria-hidden="true" />
                {t('nav.home')}
              </Link>
            </li>
            <li>
              <Link to="/events" activeProps={{ 'aria-current': 'page' }} className={navLink}>
                <Calendar className="size-4" aria-hidden="true" />
                {t('nav.events')}
              </Link>
            </li>
            <li>
              <Link to="/" hash="contact" className={navLink}>
                <Mail01 className="size-4" aria-hidden="true" />
                {t('nav.contact')}
              </Link>
            </li>
          </ul>
        </nav>
      </div>
    </header>
  );
}
