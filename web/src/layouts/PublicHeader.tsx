import { Link, useRouterState } from '@tanstack/react-router';
import { ArrowUpRight, Calendar } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { loginUrl } from '../api/auth';
import { Logo } from '../components/Logo';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import { CTA_SECONDARY, PUBLIC_WRAP } from './publicStyles';

const navLink =
  'inline-flex min-h-10 items-center gap-2 whitespace-nowrap text-ink underline-offset-[5px] outline-focus-ring hover:underline focus-visible:outline-2';

/**
 * Links each page's own content does not already offer: never the current page and, on
 * recruitment (which leads to the agenda itself), not the agenda.
 */
function navFor(path: string) {
  return (
    [
      { to: '/events', key: 'site.nav.agenda', hiddenOn: ['/events', '/recruitment'] },
      { to: '/recruitment', key: 'site.join', hiddenOn: ['/', '/recruitment'] },
    ] as const
  ).filter((item) => !(item.hiddenOn as readonly string[]).includes(path));
}

/** Public header (SSR): logo, contextual links, language, theme and member area. */
export function PublicHeader() {
  const { t } = useTranslation();
  const path = useRouterState({ select: (state) => state.location.pathname });
  const items = navFor(path);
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
        {items.length > 0 && (
          <nav aria-label={t('nav.label')} className="md:ml-2">
            <ul className="flex gap-6 font-bold text-sm">
              {items.map((item) => (
                <li key={item.to}>
                  <Link to={item.to} className={navLink}>
                    {item.to === '/events' && <Calendar className="size-5" aria-hidden="true" />}
                    <span className={item.to === '/events' ? 'nav-label' : undefined}>
                      {t(item.key)}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </nav>
        )}
        <div className="ml-auto flex items-center gap-2">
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
