import { Link, Outlet, useRouterState } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import { STRIP_FADE, useTabStrip } from './useTabStrip';

const TAB =
  '-mb-px inline-flex min-h-11 shrink-0 items-center whitespace-nowrap border-transparent border-b-2 px-3 py-2 font-semibold text-quaternary text-sm outline-focus-ring hover:text-secondary focus-visible:outline-2 focus-visible:-outline-offset-2 aria-[current=page]:border-brand-500 aria-[current=page]:text-primary';

export interface HubTab {
  to: string;
  label: string;
  /** Active on its own path only, not on the pages below it. */
  exact: boolean;
}

export interface HubNavProps {
  /** Accessible name of the navigation. */
  label: string;
  tabs: HubTab[];
  className?: string;
}

/** Sub-navigation of a module. */
export function HubNav({ label, tabs, className }: HubNavProps) {
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const strip = useTabStrip<HTMLElement>(pathname);
  return (
    <nav
      ref={strip}
      aria-label={label}
      className={cx(
        'scrollbar-hide border-secondary flex gap-1 overflow-x-auto border-b',
        STRIP_FADE,
        className,
      )}
      data-ui
    >
      {tabs.map(({ to, label, exact }) => (
        <Link
          key={to}
          to={to}
          activeOptions={{ exact, includeSearch: false }}
          activeProps={{ 'aria-current': 'page' }}
          className={TAB}
        >
          {label}
        </Link>
      ))}
    </nav>
  );
}

export interface HubLayoutProps {
  title: string;
  navLabel: string;
  tabs: HubTab[];
}

/** Module hub: sub-navigation, then the active section. */
export function HubLayout({ title, navLabel, tabs }: HubLayoutProps) {
  return (
    <div className="flex min-w-0 flex-col" data-ui>
      <p className="text-brand-secondary mb-1 text-sm font-medium">{title}</p>
      <HubNav label={navLabel} tabs={tabs} className="mb-6" />
      <Outlet />
    </div>
  );
}
