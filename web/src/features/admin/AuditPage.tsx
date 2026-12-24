import { useTranslation } from 'react-i18next';
import { listAuditRecords } from '../../api/audit';
import type { AuditFilters, AuditRecord } from '../../api/authzTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { type DateRange, DateRangeField } from '../../components/form/DateField';
import { TextFilter } from '../../components/form/TextFilter';
import { RouteModal } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilters } from '../../lib/useUrlFilters';
import { MemberPicker } from '../devices/pickers';
import { AdminHeader } from './AdminLayout';
import { AuditRecordDetail } from './AuditRecordDetail';

export const OUTCOME_TONES: Record<AuditRecord['outcome'], StatusTone> = {
  success: 'success',
  denied: 'warning',
  failure: 'error',
};

/** Local day bounds of a date range as ISO instants (`to` is exclusive: the next midnight). */
export function rangeToIso(range: DateRange | null): { from?: string; to?: string } {
  if (!range) return {};
  const to = new Date(`${range.end}T00:00:00`);
  to.setDate(to.getDate() + 1);
  return { from: new Date(`${range.start}T00:00:00`).toISOString(), to: to.toISOString() };
}

/** Filters kept in the URL; the period as local days. */
interface AuditSearch {
  actor_id?: string;
  resource?: string;
  action?: string;
  from?: string;
  to?: string;
}
const FILTER_KEYS = ['actor_id', 'resource', 'action', 'from', 'to'] as const;

/** Audit log viewer; records open in a modal. */
export function AuditPage() {
  const { t, i18n } = useTranslation();
  const details = useRouteOverlay('audit-record');
  const [search, setSearch] = useUrlFilters<AuditSearch>(FILTER_KEYS);
  const { from, to, ...criteria } = search;
  const range: DateRange | null = from && to ? { start: from, end: to } : null;
  const filters: AuditFilters = {
    ...criteria,
    ...rangeToIso(range),
  };
  const list = usePagedList(['audit', 'records'], filters, listAuditRecords, { limit: null });
  const filtered = Object.keys(search).length > 0;

  const columns: Column<AuditRecord>[] = [
    {
      id: 'time',
      header: t('audit.fields.time'),
      cell: (r) => (
        <span className="whitespace-nowrap">{formatDateTime(r.time, i18n.language)}</span>
      ),
    },
    {
      id: 'action',
      header: t('audit.fields.action'),
      isRowHeader: true,
      cell: (r) => <code>{r.action}</code>,
    },
    {
      id: 'outcome',
      header: t('audit.fields.outcome'),
      cell: (r) => (
        <StatusBadge tone={OUTCOME_TONES[r.outcome]}>
          {t(`audit.outcomes.${r.outcome}`)}
        </StatusBadge>
      ),
    },
    {
      id: 'actor',
      header: t('audit.fields.actor_id'),
      hideBelow: 'md',
      cell: (r) => (
        <span className="flex flex-wrap items-center gap-1">
          {t(`audit.actors.${r.actor_kind}`)}
          {r.actor_id && <code className="text-tertiary text-xs">{r.actor_id}</code>}
          {r.admin_mode && <StatusBadge tone="warning">{t('audit.adminMode')}</StatusBadge>}
        </span>
      ),
    },
    {
      id: 'resource',
      header: t('audit.fields.resource'),
      hideBelow: 'lg',
      cell: (r) => (r.resource ? <code className="break-all">{r.resource}</code> : '—'),
    },
  ];
  const field = (name: 'resource' | 'action', max: number) => (
    <TextFilter
      label={t(`audit.fields.${name}`)}
      value={search[name] ?? ''}
      onChange={(v) => setSearch({ ...search, [name]: v })}
      maxLength={max}
    />
  );

  return (
    <section aria-labelledby="admin-audit-title" data-ui>
      <AdminHeader section="audit" />
      <FilterBar onReset={filtered ? () => setSearch({}) : undefined}>
        <MemberPicker
          label={t('audit.fields.actor_id')}
          value={search.actor_id ?? ''}
          onChange={(v) => setSearch({ ...search, actor_id: v })}
        />
        {field('resource', 256)}
        {field('action', 96)}
        <DateRangeField
          className="sm:!w-72"
          label={t('audit.period')}
          value={range}
          onChange={(r) => setSearch({ ...search, from: r?.start, to: r?.end })}
        />
      </FilterBar>
      <DataTable
        label={t('admin.sections.audit')}
        columns={columns}
        {...list}
        getRowId={(r) => r.id}
        empty={<EmptyState compact title={t('audit.empty')} />}
        onRowAction={(r) => details.open({ id: r.id })}
        rowActions={(r) => [
          { id: 'details', label: t('audit.details'), onAction: () => details.open({ id: r.id }) },
        ]}
      />
      <RouteModal name="audit-record" title={t('audit.recordTitle')} size="lg" shareable>
        {({ id }) => (id ? <AuditRecordDetail id={id} /> : null)}
      </RouteModal>
    </section>
  );
}
