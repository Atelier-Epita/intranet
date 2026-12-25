import { Link } from '@tanstack/react-router';
import { ChevronRight } from '@untitledui/icons';
import { type KeyboardEvent, type PointerEvent, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Logo } from '../components/Logo';
import { NAV_ICONS, type NavItem, visibleNavItems } from './nav';
import { SideSubmenu, useSubmenu } from './SideSubmenu';
import { type SubmenuTab, submenuOf } from './submenus';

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
  const submenu = useSubmenu();
  return (
    <div
      className={`bg-primary text-primary flex h-full flex-col ${inSheet ? '-mx-4' : 'border-secondary @container border-r'}`}
      data-ui
    >
      <Link
        to="/app"
        activeOptions={{ exact: true }}
        className={
          inSheet
            ? 'hidden'
            : `h-topbar border-secondary text-primary flex shrink-0 items-center justify-center border-b py-1.5 outline-offset-[-2px] ${compact ? 'px-2' : 'px-4'}`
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
          {visibleNavItems(can).map((item) => (
            <SideNavItem
              key={item.key}
              item={item}
              tabs={inSheet ? [] : submenuOf(item.key, can, t)}
              submenu={submenu}
              onNavigate={onNavigate}
              inSheet={inSheet}
              compact={compact}
            />
          ))}
        </ul>
      </nav>
    </div>
  );
}

interface SideNavItemProps extends Pick<SideNavProps, 'onNavigate' | 'inSheet' | 'compact'> {
  item: NavItem;
  /** Sections shown beside the entry when there are several. */
  tabs: SubmenuTab[];
  submenu: ReturnType<typeof useSubmenu>;
}

/** Module link; hovering it, or pressing the right arrow, shows the sections of the module. */
function SideNavItem({ item, tabs, submenu, onNavigate, inSheet, compact }: SideNavItemProps) {
  const { t } = useTranslation();
  const row = useRef<HTMLLIElement>(null);
  const [byKeyboard, setByKeyboard] = useState(false);
  const Icon = NAV_ICONS[item.key];
  const label = t(`app.modules.${item.key}`);
  const hasMenu = tabs.length > 1;
  const open = hasMenu && submenu.open === item.key;

  function close() {
    // Pressed from the panel: the focus goes back to the entry instead of being lost.
    if (!row.current?.contains(document.activeElement) && byKeyboard)
      row.current?.querySelector('a')?.focus();
    setByKeyboard(false);
    submenu.show(undefined);
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === 'ArrowRight' && !open) {
      e.preventDefault();
      setByKeyboard(true);
      submenu.show(item.key);
    } else if (open && (e.key === 'ArrowLeft' || e.key === 'Escape')) {
      e.preventDefault();
      close();
    }
  }

  // The panel is a React child of the row: its pointer, key and focus events reach these handlers.
  const handlers = hasMenu && {
    onPointerEnter: (e: PointerEvent) => e.pointerType !== 'touch' && submenu.hover(item.key),
    onPointerLeave: (e: PointerEvent) => e.pointerType !== 'touch' && submenu.hover(undefined),
    onKeyDown,
  };
  return (
    <li ref={row} {...handlers}>
      <Link
        to={item.to}
        activeOptions={{ exact: item.to === '/app' }}
        activeProps={{ 'aria-current': 'page' }}
        aria-expanded={hasMenu ? open : undefined}
        onClick={() => {
          submenu.show(undefined);
          onNavigate?.();
        }}
        title={compact && !hasMenu ? label : undefined}
        className={`group text-secondary hover:bg-primary_hover hover:text-primary aria-expanded:bg-primary_hover aria-expanded:text-primary aria-[current=page]:border-brand-500 aria-[current=page]:bg-primary_hover aria-[current=page]:text-primary relative flex min-h-11 items-center gap-[0.85em] border-l-4 border-transparent py-2.5 font-bold outline-offset-[-2px] transition-colors ${compact ? 'justify-center pr-1' : 'px-4'} ${inSheet || compact ? 'text-sm' : FITTED}`}
      >
        <Icon className="size-[1.43em] shrink-0" aria-hidden="true" />
        <span className={compact ? 'sr-only' : 'truncate'}>{label}</span>
        {hasMenu && (
          <ChevronRight
            className="text-fg-quaternary absolute right-0.5 size-3.5"
            aria-hidden="true"
          />
        )}
      </Link>
      {open && (
        <SideSubmenu
          row={row}
          title={label}
          module={item.key}
          tabs={tabs}
          autoFocus={byKeyboard}
          onClose={close}
        />
      )}
    </li>
  );
}
