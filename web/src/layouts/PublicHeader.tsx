import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { loginUrl } from '../api/auth';
import { Logo } from '../components/Logo';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import { CTA_SECONDARY, PUBLIC_WRAP } from './publicStyles';

const navLink =
  'inline-flex min-h-10 items-center whitespace-nowrap text-ink underline-offset-[5px] outline-focus-ring hover:underline focus-visible:outline-2 aria-[current=page]:underline aria-[current=page]:decoration-2 aria-[current=page]:decoration-brand-500';

/** Public header (SSR): logo, navigation, language, theme and member area. Wraps on phones. */
export function PublicHeader() {
  const { t } = useTranslation();
  return (
    <header data-ui>
      <div
        className={`${PUBLIC_WRAP} flex flex-wrap items-center gap-x-6 gap-y-3 border-paper-line border-b py-4 lg:py-5`}
      >
        <Link
          to="/"
          className="inline-flex shrink-0 text-ink outline-focus-ring outline-offset-4 focus-visible:outline-2"
          aria-label={t('nav.home')}
        >
          <Logo className="block h-auto w-24 lg:w-30" title={t('common.logoAlt')} />
        </Link>
        <span className="hidden max-w-[7.5rem] text-ink-muted text-xs xl:block">
          {t('site.association')}
        </span>
        <nav
          aria-label={t('nav.label')}
          className="order-last w-full overflow-x-auto lg:order-none lg:ml-auto lg:w-auto"
        >
          <ul className="flex justify-between gap-4 font-bold text-sm sm:justify-start lg:gap-7">
            <li>
              <Link
                to="/"
                hash="workshops"
                activeOptions={{ includeHash: true }}
                className={navLink}
              >
                {t('site.nav.workshops')}
              </Link>
            </li>
            <li>
              <Link to="/events" activeProps={{ 'aria-current': 'page' }} className={navLink}>
                {t('site.nav.agenda')}
              </Link>
            </li>
            <li>
              <Link to="/" hash="contact" activeOptions={{ includeHash: true }} className={navLink}>
                {t('nav.contact')}
              </Link>
            </li>
            <li>
              <Link to="/recruitment" activeProps={{ 'aria-current': 'page' }} className={navLink}>
                {t('site.join')}
              </Link>
            </li>
          </ul>
        </nav>
        <div className="ml-auto flex items-center gap-2 lg:ml-0">
          <LanguageSwitcher />
          <ThemeToggle />
          <a href={loginUrl()} className={`${CTA_SECONDARY} ml-1 max-sm:hidden`}>
            {t('site.nav.members')} <ArrowUpRight aria-hidden="true" />
          </a>
          <a
            href={loginUrl()}
            className={`${CTA_SECONDARY} size-9 min-h-9 px-0 sm:hidden`}
            aria-label={t('site.nav.members')}
          >
            <ArrowUpRight aria-hidden="true" />
          </a>
        </div>
      </div>
    </header>
  );
}
