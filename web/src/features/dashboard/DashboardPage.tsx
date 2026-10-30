import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { PageHeader } from '../../components/PageHeader';
import { formatDay, isoDay } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { FINANCE_PERMISSIONS } from '../finance/access';
import { ApprovalsWidget } from './ApprovalsWidget';
import { BorrowingsWidget } from './BorrowingsWidget';
import { EventsWidget } from './EventsWidget';
import { FinanceWidget } from './FinanceWidget';
import { InventoryWidget } from './InventoryWidget';
import { NotificationsWidget } from './NotificationsWidget';
import { ProjectsWidget } from './ProjectsWidget';
import { QuickActions } from './QuickActions';

const SUMMARY_PERMISSIONS = [
  Permissions.invoiceRead,
  Permissions.purchaseApprove,
  Permissions.expenseApprove,
  Permissions.budgetManage,
  Permissions.purchaseRead,
];

/**
 * Task-first dashboard: operational follow-ups precede secondary activity.
 * Independent loading and permission gates remain unchanged.
 */
export function DashboardPage() {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const any = (permissions: readonly string[]) => permissions.some((p) => can(p));
  const borrowing = any([Permissions.borrowingRead, Permissions.borrowingCreate]);
  const approvals = any([
    Permissions.borrowingApprove,
    Permissions.purchaseApprove,
    Permissions.expenseApprove,
  ]);
  const inventory = can(Permissions.inventoryRead);
  const hasPriority = approvals || borrowing || inventory;
  const finance = any(SUMMARY_PERMISSIONS) && any(FINANCE_PERMISSIONS);

  return (
    <section aria-labelledby="dashboard-title" data-ui>
      <PageHeader
        titleId="dashboard-title"
        eyebrow={t('dashboard.title')}
        title={t('dashboard.greeting', { name: me.display_name })}
        description={t('dashboard.lead', { date: formatDay(isoDay(new Date()), i18n.language) })}
      />
      <QuickActions />
      <div
        className={`atelier-workspace-grid grid items-start gap-6 ${hasPriority ? 'xl:grid-cols-[minmax(0,1.35fr)_minmax(19rem,1fr)]' : ''}`}
      >
        {hasPriority && (
          <div className="atelier-widgets grid min-w-0 content-start gap-4">
            <div className="atelier-group-heading">
              <h2 className="font-semibold text-lg text-primary">
                {t('dashboard.sections.priority')}
              </h2>
              <p className="mt-1 text-sm text-tertiary">{t('dashboard.sections.priorityLead')}</p>
            </div>
            {approvals && <ApprovalsWidget />}
            {borrowing && <BorrowingsWidget />}
            {inventory && <InventoryWidget />}
          </div>
        )}
        <div className="atelier-widgets grid min-w-0 content-start gap-4">
          <div className="atelier-group-heading">
            <h2 className="font-semibold text-lg text-primary">
              {t('dashboard.sections.activity')}
            </h2>
            <p className="mt-1 text-sm text-tertiary">{t('dashboard.sections.activityLead')}</p>
          </div>
          {can(Permissions.eventsRead) && <EventsWidget />}
          {can(Permissions.projectsRead) && <ProjectsWidget />}
          {finance && <FinanceWidget />}
          <NotificationsWidget />
        </div>
      </div>
    </section>
  );
}
