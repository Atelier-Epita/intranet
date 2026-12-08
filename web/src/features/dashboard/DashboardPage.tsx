import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { PageHeader } from '../../components/PageHeader';
import { formatDay, isoDay } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { FINANCE_PERMISSIONS } from '../finance/access';
import { ReservationCard } from '../orders/ReservationCard';
import { ApprovalsWidget } from './ApprovalsWidget';
import { BorrowingsWidget } from './BorrowingsWidget';
import { EventsWidget } from './EventsWidget';
import { FinanceWidget } from './FinanceWidget';
import { InventoryWidget } from './InventoryWidget';
import { NotificationsWidget } from './NotificationsWidget';
import { ProjectsWidget } from './ProjectsWidget';
import { QuickActions } from './QuickActions';

/** Finance figures exposed by the summary endpoint. */
const SUMMARY_PERMISSIONS = [
  Permissions.invoiceRead,
  Permissions.purchaseApprove,
  Permissions.expenseApprove,
  Permissions.budgetManage,
  Permissions.purchaseRead,
];

/**
 * Tableau de bord (`/app`): permission-aware widgets aggregating what matters for the user.
 * Each widget loads independently; the grid goes from one column (phones) to three.
 */
export function DashboardPage() {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const any = (permissions: readonly string[]) => permissions.some((p) => can(p));
  const borrowing = any([Permissions.borrowingRead, Permissions.borrowingCreate]);
  const finance = any(SUMMARY_PERMISSIONS) && any(FINANCE_PERMISSIONS);

  return (
    <section aria-labelledby="dashboard-title" data-ui>
      <PageHeader
        titleId="dashboard-title"
        title={t('dashboard.greeting', { name: me.display_name })}
        description={t('dashboard.lead', { date: formatDay(isoDay(new Date()), i18n.language) })}
      />
      {can(Permissions.ordersProduce) && (
        <div className="mb-4 empty:hidden sm:mb-6">
          <ReservationCard />
        </div>
      )}
      <QuickActions />
      <div className="atelier-widgets grid items-start gap-4 sm:gap-6 md:grid-cols-2 2xl:grid-cols-3">
        {borrowing && <BorrowingsWidget />}
        <ApprovalsWidget />
        {can(Permissions.eventsRead) && <EventsWidget />}
        {can(Permissions.inventoryRead) && <InventoryWidget />}
        {can(Permissions.projectsRead) && <ProjectsWidget />}
        {finance && <FinanceWidget />}
        <NotificationsWidget />
      </div>
    </section>
  );
}
