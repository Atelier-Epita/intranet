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
  /** Icons only; the labels stay as tooltips and for screen readers. */
  compact?: boolean;
}

/**
 * Text as large as the longest label ("Tableau de bord") allows, so that the room left beside it is
 * the same at every width: 2.25rem of border and padding, then 10.05em of icon, gap and
 * label. Precise rendering: letter widths rounded to pixels would not follow the size.
 */
const FITTED =
  'text-[clamp(0.875rem,calc((100cqi-2.25rem)/10.05),1.5rem)] [text-rendering:geometricPrecision]';

/**
 * Sidebar content: logo and module links. Items are deliberately rectangular (full-width rows,
 * no rounded pills); the active item gets a yellow left bar. Labels, icons and logo grow with the
 * width of the sidebar.
 */
export function SideNav({ can, id, onNavigate, inSheet, compact }: SideNavProps) {
  const { t } = useTranslation();
  return (
    <div
      className={`flex h-full flex-col bg-primary text-primary ${inSheet ? '-mx-4' : '@container border-secondary border-r'}`}
      data-ui
    >
      <Link
        to="/app"
        activeOptions={{ exact: true }}
        className={
          inSheet
            ? 'hidden'
            : `flex h-topbar shrink-0 items-center justify-center border-secondary border-b py-1.5 text-primary outline-offset-[-2px] ${compact ? 'px-2' : 'px-4'}`
        }
        aria-label={t('app.modules.dashboard')}
        onClick={onNavigate}
      >
        <Logo
          className="block h-auto max-h-full w-[clamp(3rem,50cqi,10rem)] max-w-full"
          title={t('common.logoAlt')}
        />
      </Link>
      <nav id={id} aria-label={t('app.navLabel')} className="flex-1 overflow-y-auto py-3">
        <ul className="flex flex-col">
          {visibleNavItems(can).map((item) => {
            const Icon = NAV_ICONS[item.key];
            const label = t(`app.modules.${item.key}`);
            return (
              <li key={item.key}>
                <Link
                  to={item.to}
                  activeOptions={{ exact: item.to === '/app' }}
                  activeProps={{ 'aria-current': 'page' }}
                  onClick={onNavigate}
                  title={compact ? label : undefined}
                  className={`group flex min-h-11 items-center gap-[0.85em] border-transparent border-l-4 py-2.5 font-bold text-secondary outline-offset-[-2px] transition-colors hover:bg-primary_hover hover:text-primary aria-[current=page]:border-brand-500 aria-[current=page]:bg-primary_hover aria-[current=page]:text-primary ${compact ? 'justify-center pr-1' : 'px-4'} ${inSheet || compact ? 'text-sm' : FITTED}`}
                >
                  <Icon className="size-[1.43em] shrink-0" aria-hidden="true" />
                  <span className={compact ? 'sr-only' : 'truncate'}>{label}</span>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
    </div>
  );
}
