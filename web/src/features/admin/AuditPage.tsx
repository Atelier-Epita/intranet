import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listAuditRecords } from '../../api/audit';
import type { AuditFilters, AuditRecord } from '../../api/authzTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { type DateRange, DateRangeField } from '../../components/form/DateField';
import { TextInput } from '../../components/form/fields';
import { RouteModal } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { compact } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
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

/** Audit log viewer (sensitive: may require a step-up); records open in a modal. */
export function AuditPage() {
  const { t, i18n } = useTranslation();
  const details = useRouteOverlay('audit-record');
  const [text, setText] = useState({ actor_id: '', resource: '', action: '' });
  const [range, setRange] = useState<DateRange | null>(null);
  const debounced = useDebouncedValue(text, 400);
  const filters: AuditFilters = compact({
    actor_id: debounced.actor_id.trim() || undefined,
    resource: debounced.resource.trim() || undefined,
    action: debounced.action.trim() || undefined,
    ...rangeToIso(range),
  });
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: ['audit', 'records', filters, pager.cursor],
    queryFn: ({ signal }) => listAuditRecords({ ...filters, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const filtered = Boolean(text.actor_id || text.resource || text.action || range);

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
  const field = (name: keyof typeof text, max: number) => (
    <TextInput
      label={t(`audit.fields.${name}`)}
      value={text[name]}
      onChange={(v) => setText({ ...text, [name]: v })}
      maxLength={max}
    />
  );

  return (
    <section aria-labelledby="admin-audit-title" data-ui>
      <AdminHeader section="audit" />
      <FilterBar
        onReset={
          filtered
            ? () => {
                setText({ actor_id: '', resource: '', action: '' });
                setRange(null);
              }
            : undefined
        }
      >
        <MemberPicker
          label={t('audit.fields.actor_id')}
          value={text.actor_id}
          onChange={(v) => setText({ ...text, actor_id: v })}
        />
        {field('resource', 256)}
        {field('action', 96)}
        <DateRangeField
          className="sm:!w-72"
          label={t('audit.period')}
          value={range}
          onChange={setRange}
        />
      </FilterBar>
      <DataTable
        label={t('admin.sections.audit')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(r) => r.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('audit.empty')} />}
        onRowAction={(r) => details.open({ id: r.id })}
        rowActions={(r) => [
          { id: 'details', label: t('audit.details'), onAction: () => details.open({ id: r.id }) },
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      <RouteModal name="audit-record" title={t('audit.recordTitle')} size="lg">
        {({ id }) => (id ? <AuditRecordDetail id={id} /> : null)}
      </RouteModal>
    </section>
  );
}
