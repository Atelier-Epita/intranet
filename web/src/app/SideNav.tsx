import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { Logo } from '../components/Logo';
import { NAV_ICONS, visibleNavItems } from './nav';

/** Module navigation filtered by the user's permissions. */
interface SideNavProps {
  can: (permission?: string) => boolean;
  id: string;
  /** Called after a link is followed (closes the mobile drawer). */
  onNavigate?: () => void;
  /** Inside the phone bottom sheet: no logo header, no side border. */
  inSheet?: boolean;
}

/**
 * Sidebar content: logo and module links. Items are deliberately rectangular (full-width rows,
 * no rounded pills); the active item gets a yellow left bar.
 */
export function SideNav({ can, id, onNavigate, inSheet }: SideNavProps) {
  const { t } = useTranslation();
  return (
    <div
      className={`flex h-full flex-col bg-primary text-primary ${inSheet ? '-mx-4' : 'border-secondary border-r'}`}
      data-ui
    >
      <Link
        to="/app"
        activeOptions={{ exact: true }}
        className={
          inSheet
            ? 'hidden'
            : 'flex h-topbar shrink-0 items-center justify-center border-secondary border-b px-12 py-1.5 text-primary outline-offset-[-2px]'
        }
        aria-label={t('app.modules.dashboard')}
        onClick={onNavigate}
      >
        <Logo className="block h-auto max-h-full w-32 max-w-full" title={t('common.logoAlt')} />
      </Link>
      <nav id={id} aria-label={t('app.navLabel')} className="flex-1 overflow-y-auto py-3">
        <ul className="flex flex-col">
          {visibleNavItems(can).map((item) => {
            const Icon = NAV_ICONS[item.key];
            return (
              <li key={item.key}>
                <Link
                  to={item.to}
                  activeOptions={{ exact: item.to === '/app' }}
                  activeProps={{ 'aria-current': 'page' }}
                  onClick={onNavigate}
                  className="group flex min-h-11 items-center gap-3 border-transparent border-l-4 px-4 py-2.5 font-bold text-secondary text-sm outline-offset-[-2px] transition-colors hover:bg-primary_hover hover:text-primary aria-[current=page]:border-brand-500 aria-[current=page]:bg-primary_hover aria-[current=page]:text-primary"
                >
                  <Icon className="size-5 shrink-0" aria-hidden="true" />
                  <span className="truncate">{t(`app.modules.${item.key}`)}</span>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
    </div>
  );
}
