import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getDashboard } from '../../api/salesFollow';
import type { Dashboard, DashboardRow } from '../../api/salesFollowTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { PageHeader } from '../../components/PageHeader';
import { PanelSection } from '../../components/PanelSection';
import { ProgressBar } from '../../components/ProgressBar';
import { StatCard } from '../../components/StatCard';
import { formatDate } from '../../lib/dates';
import { formatMoney, formatRate } from '../../lib/money';
import { Permissions as P } from '../../lib/permissions';
import { salesKeys } from './access';
import { OrderStatusBadge } from './orderUi';

function useColumns(lang: string): Column<DashboardRow>[] {
  const { t } = useTranslation();
  const { can } = useSession();
  const canOpen = can(P.projectsRead) || can(P.projectItemRead);
  return [
    {
      id: 'number',
      header: t('sales.dashboard.order'),
      isRowHeader: true,
      cell: (r) => (
        <Link
          to="/app/sales/orders"
          search={{ panel: 'order', id: r.order_id }}
          className="text-brand-secondary font-medium hover:underline"
        >
          {r.number}
        </Link>
      ),
    },
    {
      id: 'status',
      header: t('sales.orders.fields.status'),
      cell: (r) => <OrderStatusBadge status={r.status} />,
    },
    {
      id: 'delivery',
      header: t('sales.dashboard.delivery'),
      hideBelow: 'sm',
      cell: (r) => (
        <span className={r.late ? 'text-error-primary font-medium' : undefined}>
          {r.delivery_date ? formatDate(r.delivery_date, lang) : '—'}
          {r.late && ` · ${t('sales.dashboard.lateFlag')}`}
        </span>
      ),
    },
    {
      id: 'progress',
      header: t('sales.dashboard.completion'),
      cell: (r) => (
        <span className="flex items-center gap-2">
          <ProgressBar
            percent={r.percent}
            className="w-20 shrink-0"
            label={t('sales.dashboard.progressOf', { number: r.number })}
          />
          <span className="whitespace-nowrap tabular-nums">{r.percent} %</span>
          {r.project_id && canOpen && (
            <Link
              to="/app/projects"
              search={{ panel: 'project', id: r.project_id, tab: 'production' }}
              className="text-brand-secondary hover:underline"
              aria-label={t('sales.dashboard.openProject', { number: r.number })}
            >
              {t('sales.dashboard.project')}
            </Link>
          )}
        </span>
      ),
    },
    {
      id: 'issues',
      header: t('sales.dashboard.issues'),
      hideBelow: 'md',
      className: 'tabular-nums',
      cell: (r) => `${r.failed_units} / ${r.waiting}`,
    },
    {
      id: 'margin',
      header: t('sales.dashboard.margin'),
      hideBelow: 'md',
      className: 'tabular-nums',
      cell: (r) =>
        r.revenue_cents > 0
          ? `${formatMoney(r.margin_cents, lang)} (${formatRate(r.margin_bp, lang)})`
          : '—',
    },
  ];
}

function Summary({ d, lang }: { d: Dashboard; lang: string }) {
  const { t } = useTranslation();
  const tiles = [
    ['active', String(d.rows.length)],
    ['completion', `${d.progress.percent} %`],
    ['late', String(d.late), d.late ? 'error' : undefined],
    ['waiting', String(d.waiting)],
    ['in_progress', String(d.progress.in_progress)],
    ['rework', `${d.failed_units} / ${d.units} (${formatRate(d.rework_bp, lang)})`],
  ] as const;
  return (
    <div className="mb-6 grid gap-3 @md:grid-cols-2 @3xl:grid-cols-3">
      {tiles.map(([key, value, tone]) => (
        <StatCard key={key} label={t(`sales.dashboard.${key}`)} value={value} tone={tone} />
      ))}
    </div>
  );
}

function Body({ d, lang }: { d: Dashboard; lang: string }) {
  const { t } = useTranslation();
  const columns = useColumns(lang);
  return (
    <>
      <Summary d={d} lang={lang} />
      <PanelSection title={t('sales.dashboard.orders')}>
        <DataTable<DashboardRow>
          label={t('sales.dashboard.orders')}
          columns={columns}
          rows={d.rows}
          getRowId={(r) => r.order_id}
          empty={<EmptyState title={t('sales.dashboard.empty')} compact />}
        />
      </PanelSection>
    </>
  );
}

/** Manager dashboard (`sales.dashboard.read`): the active orders, their progress and margin. */
export function DashboardPage() {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.dashboard(),
    queryFn: ({ signal }) => getDashboard(signal),
    refetchInterval: 60_000,
  });
  return (
    <section aria-labelledby="dashboard-title" data-ui>
      <PageHeader
        titleId="dashboard-title"
        title={t('sales.sections.dashboard')}
        description={t('sales.dashboard.description')}
      />
      <QueryState query={query} lines={6}>
        {(d) => <Body d={d} lang={i18n.language} />}
      </QueryState>
    </section>
  );
}
