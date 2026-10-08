import { useQuery } from '@tanstack/react-query';
import { Link, type LinkProps } from '@tanstack/react-router';
import { ClipboardCheck } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listSheets } from '../../api/borrowing';
import { getFinanceSummary } from '../../api/financeOps';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { borrowingKeys } from '../borrowing/queries';
import { financeKeys } from '../finance/queries';
import { rowLink, Widget, WidgetList, WidgetRow } from './Widget';

interface Pending {
  key: string;
  label: string;
  count: number;
  link: LinkProps;
}

/**
 * Items waiting for the user's approval: borrowing sheets (`borrowing.sheet.approve`), purchases
 * and expense claims (finance approvers). Only rendered for approvers.
 */
export function ApprovalsWidget() {
  const { t } = useTranslation();
  const { can } = useSession();
  const sheets = can(Permissions.borrowingApprove);
  const finance = can(Permissions.purchaseApprove) || can(Permissions.expenseApprove);
  const query = useQuery({
    queryKey: [...borrowingKeys.all, ...financeKeys.all, 'dashboard-approvals', sheets, finance],
    queryFn: async ({ signal }): Promise<Pending[]> => {
      const [pendingSheets, summary] = await Promise.all([
        sheets
          ? listSheets({ status: 'pending_approval', limit: 50 }, signal)
          : Promise.resolve(null),
        finance ? getFinanceSummary({}, signal) : Promise.resolve(null),
      ]);
      const rows: Pending[] = [];
      if (pendingSheets) {
        rows.push({
          key: 'sheets',
          label: t('dashboard.approvals.sheets'),
          count: pendingSheets.items.length,
          link: { to: '/app/borrowing' },
        });
      }
      const approvals = summary?.approvals;
      if (approvals?.purchases !== undefined) {
        rows.push({
          key: 'purchases',
          label: t('dashboard.approvals.purchases'),
          count: approvals.purchases,
          link: { to: '/app/finance/purchases' },
        });
      }
      if (approvals?.expenses !== undefined) {
        rows.push({
          key: 'expenses',
          label: t('dashboard.approvals.expenses'),
          count: approvals.expenses,
          link: { to: '/app/finance/expenses' },
        });
      }
      return rows.filter((r) => r.count > 0);
    },
    enabled: sheets || finance,
  });
  if (!sheets && !finance) return null;
  return (
    <Widget
      title={t('dashboard.approvals.title')}
      icon={ClipboardCheck}
      query={query}
      empty={t('dashboard.approvals.empty')}
      isEmpty={(rows) => rows.length === 0}
    >
      {(rows) => (
        <WidgetList>
          {rows.map((row) => (
            <WidgetRow
              key={row.key}
              title={
                <Link {...row.link} className={rowLink}>
                  {row.label}
                </Link>
              }
              aside={
                <span className="inline-flex min-w-7 justify-center rounded-full bg-brand-solid px-2 py-0.5 font-semibold text-black text-sm">
                  {row.count}
                </span>
              }
            />
          ))}
        </WidgetList>
      )}
    </Widget>
  );
}
