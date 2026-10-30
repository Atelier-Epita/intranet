import { Link, type LinkProps } from '@tanstack/react-router';
import {
  AlertTriangle,
  CalendarPlus01,
  FolderPlus,
  Receipt,
  SwitchHorizontal01,
} from '@untitledui/icons';
import type { FC } from 'react';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { type Permission, Permissions } from '../../lib/permissions';

interface QuickAction {
  key: 'event' | 'borrowing' | 'issue' | 'project' | 'expense';
  permission: Permission;
  icon: FC<{ className?: string }>;
  link: LinkProps;
}

const ACTIONS: readonly QuickAction[] = [
  {
    key: 'event',
    permission: Permissions.eventsCreate,
    icon: CalendarPlus01,
    link: { to: '/app/events', search: { modal: 'event-new' } },
  },
  {
    key: 'borrowing',
    permission: Permissions.borrowingCreate,
    icon: SwitchHorizontal01,
    link: { to: '/app/borrowing', search: { modal: 'sheet-new' } },
  },
  {
    key: 'issue',
    permission: Permissions.issueReport,
    icon: AlertTriangle,
    link: { to: '/app/inventory' },
  },
  {
    key: 'project',
    permission: Permissions.projectsCreate,
    icon: FolderPlus,
    link: { to: '/app/projects', search: { modal: 'project-new' } },
  },
  {
    key: 'expense',
    permission: Permissions.expenseSubmit,
    icon: Receipt,
    link: { to: '/app/finance/expenses/new' },
  },
];

/** Shortcuts to the most common creations, filtered by permission. */
export function QuickActions() {
  const { t } = useTranslation();
  const { can } = useSession();
  const actions = ACTIONS.filter((a) => can(a.permission));
  if (actions.length === 0) return null;
  return (
    <nav aria-label={t('dashboard.quick.title')} className="mb-6" data-ui>
      <ul className="flex flex-wrap gap-2 sm:gap-3">
        {actions.map(({ key, icon: Icon, link }, index) => (
          <li key={key}>
            <Link
              {...link}
              className={
                index === 0
                  ? 'inline-flex min-h-11 items-center gap-2 rounded-lg bg-brand-solid px-4 py-2.5 font-semibold text-black text-sm shadow-xs outline-focus-ring transition-colors hover:bg-brand-solid_hover focus-visible:outline-2 focus-visible:outline-offset-2'
                  : 'inline-flex min-h-11 items-center gap-2 rounded-lg bg-primary px-3.5 py-2.5 font-medium text-secondary text-sm outline-focus-ring ring-1 ring-primary ring-inset transition-colors hover:bg-primary_hover focus-visible:outline-2 focus-visible:outline-offset-2'
              }
            >
              <Icon
                className={index === 0 ? 'size-5 text-black' : 'size-5 text-fg-quaternary'}
                aria-hidden="true"
              />
              {t(`dashboard.quick.${key}`)}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
