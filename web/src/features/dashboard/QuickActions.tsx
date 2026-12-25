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

/** Creations the user is allowed to start. */
export function visibleQuickActions(can: (permission?: string) => boolean) {
  return ACTIONS.filter((action) => can(action.permission));
}

/** Shortcuts to the most common creations, filtered by permission. */
export function QuickActions() {
  const { t } = useTranslation();
  const { can } = useSession();
  const actions = visibleQuickActions(can);
  if (actions.length === 0) return null;
  return (
    <nav aria-label={t('dashboard.quick.title')} className="mb-6 max-lg:hidden" data-ui>
      <ul className="flex flex-wrap gap-2 sm:gap-3">
        {actions.map(({ key, icon: Icon, link }) => (
          <li key={key}>
            <Link
              {...link}
              className="touch-target bg-primary text-secondary outline-focus-ring ring-primary hover:bg-primary_hover relative inline-flex min-h-10 items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-semibold shadow-xs ring-1 ring-inset focus-visible:outline-2 focus-visible:outline-offset-2"
            >
              <Icon className="text-fg-quaternary size-5" aria-hidden="true" />
              {t(`dashboard.quick.${key}`)}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
