import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getDashboard } from '../../api/salesFollow';
import type { Dashboard, DashboardRow } from '../../api/salesProductionTypes';
import { QueryState } from '../../app/QueryState';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { PageHeader } from '../../components/PageHeader';
import { PanelSection } from '../../components/PanelSection';
import { StatCard } from '../../components/StatCard';
import { formatDateTime } from '../../lib/dates';
import { formatMoney, formatRate } from '../../lib/money';
import { salesKeys } from './access';
import { OrderStatusBadge } from './orderUi';

function Bar({ percent, label }: { percent: number; label: string }) {
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className="h-2 w-24 overflow-hidden rounded-full bg-secondary"
    >
      <div className="h-full bg-brand-solid" style={{ width: `${percent}%` }} />
    </div>
  );
}

function useColumns(lang: string): Column<DashboardRow>[] {
  const { t } = useTranslation();
  return [
    {
      id: 'number',
      header: t('sales.dashboard.order'),
      isRowHeader: true,
      cell: (r) => (
        <Link
          to="/app/sales/production"
          search={{ order: r.order_id }}
          className="font-medium text-brand-secondary hover:underline"
        >
          {r.number}
        </Link>
      ),
    },
    {
      id: 'status',
      header: t('sales.orders.fields.status'),
      cell: (r) => <OrderStatusBadge status={r.status as never} />,
    },
    {
      id: 'delivery',
      header: t('sales.dashboard.delivery'),
      hideBelow: 'sm',
      cell: (r) => (
        <span className={r.late ? 'font-medium text-error-primary' : undefined}>
          {r.delivery_date || '—'}
          {r.late && ` · ${t('sales.dashboard.lateFlag')}`}
        </span>
      ),
    },
    {
      id: 'progress',
      header: t('sales.dashboard.completion'),
      cell: (r) => (
        <span className="flex items-center gap-2">
          <Bar percent={r.percent} label={t('sales.production.progressLabel')} />
          <span className="tabular-nums">{r.percent}%</span>
        </span>
      ),
    },
    {
      id: 'issues',
      header: t('sales.dashboard.issues'),
      hideBelow: 'md',
      cell: (r) => t('sales.dashboard.issuesValue', { failed: r.failed_units, blocked: r.blocked }),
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
  const { todo = 0, in_progress: running = 0, done = 0, failed = 0 } = d.progress.tasks;
  type Tile =
    | 'active'
    | 'completion'
    | 'late'
    | 'blocked'
    | 'rework'
    | 'tasksOpen'
    | 'tasksDone'
    | 'tasksFailed';
  const tiles: [Tile, string, 'error'?][] = [
    ['active', String(d.rows.length)],
    ['completion', `${d.progress.percent}%`],
    ['late', String(d.late), d.late ? 'error' : undefined],
    ['blocked', String(d.blocked), d.blocked ? 'error' : undefined],
    ['rework', `${d.failed_units} / ${d.units} (${formatRate(d.rework_bp, lang)})`],
    ['tasksOpen', String(todo + running)],
    ['tasksDone', String(done)],
    ['tasksFailed', String(failed)],
  ];
  return (
    <div className="mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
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
      <div className="mt-6 grid gap-6 lg:grid-cols-2">
        <PanelSection title={t('sales.dashboard.workload')}>
          {d.workload.length === 0 ? (
            <p className="text-sm text-tertiary">{t('sales.dashboard.noWorkload')}</p>
          ) : (
            <ul className="flex flex-col gap-1 text-sm">
              {d.workload.map((l) => (
                <li key={l.assignee ?? ''} className="flex justify-between gap-2">
                  <span>{l.assignee || t('sales.dashboard.unassigned')}</span>
                  <span className="text-secondary tabular-nums">
                    {t('sales.dashboard.loadValue', { todo: l.todo, progress: l.in_progress })}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </PanelSection>
        <PanelSection title={t('sales.dashboard.activity')}>
          {d.activity.length === 0 ? (
            <p className="text-sm text-tertiary">{t('sales.dashboard.noActivity')}</p>
          ) : (
            <ul className="flex flex-col gap-1 text-secondary text-sm">
              {d.activity.map((e) => (
                <li key={e.id}>
                  {formatDateTime(e.at, lang)} — {e.actor} —{' '}
                  {t(`sales.production.events.${e.action}`, { defaultValue: e.action })}
                </li>
              ))}
            </ul>
          )}
        </PanelSection>
      </div>
    </>
  );
}

/** Manager dashboard (`sales.dashboard.read`): the active orders, their progress and margin. */
export function DashboardPage() {
  const { t, i18n } = useTranslation();
  const [site] = useState('');
  const query = useQuery({
    queryKey: salesKeys.dashboard(site),
    queryFn: ({ signal }) => getDashboard(site || undefined, signal),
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
