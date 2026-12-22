import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { loginUrl } from '../api/auth';
import { Logo } from '../components/Logo';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import { PublicNav } from './PublicNav';
import { CTA_SECONDARY, PUBLIC_WRAP } from './publicStyles';

/** Public header (SSR): logo, main navigation, language, theme and member area. */
export function PublicHeader() {
  const { t } = useTranslation();
  return (
    <header data-ui>
      <div
        className={`${PUBLIC_WRAP} flex flex-wrap items-center gap-x-6 gap-y-2 border-paper-line border-b py-3`}
      >
        <Link
          to="/"
          className="inline-flex shrink-0 text-ink outline-focus-ring outline-offset-4 focus-visible:outline-2"
          aria-label={t('nav.home')}
        >
          <Logo className="block h-auto w-24 lg:w-28" title={t('common.logoAlt')} />
        </Link>
        <span className="hidden max-w-[7.5rem] text-ink-muted text-xs xl:block">
          {t('site.association')}
        </span>
        <PublicNav />
        <div className="ml-auto flex flex-wrap items-center justify-end gap-2">
          <LanguageSwitcher />
          <ThemeToggle />
          <a href={loginUrl()} className={`${CTA_SECONDARY} rounded max-sm:px-2`}>
            <span className="max-sm:hidden">{t('site.nav.members')}</span>
            <span className="sm:hidden">{t('site.nav.membersShort')}</span>
            <ArrowUpRight className="max-sm:hidden" aria-hidden="true" />
          </a>
        </div>
      </div>
    </header>
  );
}
