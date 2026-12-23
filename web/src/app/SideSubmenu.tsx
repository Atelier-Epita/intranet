import { Link } from '@tanstack/react-router';
import { type KeyboardEvent, type RefObject, useEffect, useRef, useState } from 'react';
import { Popover } from 'react-aria-components';
import { type ModuleKey, NAV_ICONS } from './nav';
import type { SubmenuTab } from './submenus';

/** Long enough to ignore a pointer crossing the sidebar, or cutting a corner towards the panel. */
const OPEN_DELAY = 120;
const CLOSE_DELAY = 250;

/** Which submenu is open; one at a time, changed by the pointer after a short delay. */
export function useSubmenu() {
  const [open, setOpen] = useState<ModuleKey>();
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const show = (key: ModuleKey | undefined) => {
    clearTimeout(timer.current);
    setOpen(key);
  };
  const hover = (key: ModuleKey | undefined) => {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setOpen(key), key ? OPEN_DELAY : CLOSE_DELAY);
  };
  return { open, show, hover };
}

/** Moves the focus between the links of the panel. */
function onArrow(e: KeyboardEvent<HTMLElement>) {
  const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
  if (!step) return;
  e.preventDefault();
  const links = [...e.currentTarget.querySelectorAll('a')];
  const at = links.indexOf(document.activeElement as HTMLAnchorElement);
  links[(at + step + links.length) % links.length]?.focus();
}

interface SideSubmenuProps {
  /** Sidebar row the panel is attached to. */
  row: RefObject<HTMLElement | null>;
  module: ModuleKey;
  title: string;
  tabs: SubmenuTab[];
  /** Opened with the keyboard: the focus enters the panel. */
  autoFocus: boolean;
  onClose: () => void;
}

/** Sections of a module, in a panel beside its sidebar entry. */
export function SideSubmenu({ row, module, title, tabs, autoFocus, onClose }: SideSubmenuProps) {
  const nav = useRef<HTMLElement>(null);
  const Icon = NAV_ICONS[module];
  useEffect(() => {
    if (autoFocus) nav.current?.querySelector('a')?.focus();
  }, [autoFocus]);
  return (
    <Popover
      isNonModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      triggerRef={row}
      placement="right top"
      offset={0}
      className="side-submenu entering:fade-in entering:slide-in-from-left-2 z-40 min-w-56 entering:animate-in overflow-y-auto rounded-r-xl bg-primary shadow-xl ring-1 ring-secondary duration-150 ease-out motion-reduce:animate-none"
      data-module={module}
    >
      <nav ref={nav} aria-label={title} onKeyDown={onArrow} data-ui>
        <p className="flex items-center gap-2.5 px-4 py-3 font-bold text-md text-primary">
          <Icon className="size-5 shrink-0" aria-hidden="true" />
          {title}
        </p>
        <ul className="flex flex-col py-1">
          {tabs.map(({ to, label, exact, icon: TabIcon, group }, i) => (
            <li
              key={to}
              className={
                i > 0 && group !== tabs[i - 1]?.group
                  ? 'mt-0.5 border-secondary border-t pt-0.5'
                  : undefined
              }
            >
              <Link
                to={to}
                activeOptions={{ exact, includeSearch: false }}
                activeProps={{ 'aria-current': 'page' }}
                onClick={onClose}
                className="flex min-h-11 items-center gap-3 whitespace-nowrap border-transparent border-l-4 py-1.5 pr-6 pl-3 font-semibold text-secondary text-sm outline-offset-[-2px] transition-colors hover:bg-primary_hover hover:text-primary aria-[current=page]:border-brand-500 aria-[current=page]:bg-primary_hover aria-[current=page]:text-primary"
              >
                <span className="side-submenu-icon flex size-8 shrink-0 items-center justify-center rounded-lg transition-colors">
                  <TabIcon className="size-4.5" aria-hidden="true" />
                </span>
                {label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </Popover>
  );
}
