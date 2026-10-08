import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';
import { cancelJob, consumeJob, listJobs, retryJob } from '../../api/devices';
import type { Job, JobFilters } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { DeviceStatusBadge, StockState } from './common';
import { cancellable, deviceKeys, PAGE_SIZE, retryable } from './queries';

/** Short description of a job payload (label code and copies, notes). */
export function jobSummary(job: Job, t: TFunction) {
  const p = job.payload ?? {};
  if (job.type === 'label') {
    return t('devices.jobs.labelSummary', {
      code: String(p.short_code ?? '?'),
      copies: Number(p.copies ?? 1),
    });
  }
  if (job.type === 'manual') return job.notes ?? '';
  const raw = JSON.stringify(p);
  return raw.length > 80 ? `${raw.slice(0, 79)}…` : raw;
}

export interface JobsTableProps {
  filters: JobFilters;
  /** Accessible name of the table. */
  label: string;
  /** Shows the device of each job (queue view). */
  showDevice?: boolean;
}

/** Jobs, newest first, with cancel / retry / stock retry actions. */
export function JobsTable({ filters, label, showDevice }: JobsTableProps) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const confirm = useConfirm();
  const client = useQueryClient();
  const resetKey = JSON.stringify(filters);
  const pager = useCursorPagination(resetKey);
  const query = useQuery({
    queryKey: [...deviceKeys.jobs(), resetKey, pager.cursor],
    queryFn: ({ signal }) =>
      listJobs({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  const done = (message: string) => () => {
    toast.success(message);
    void client.invalidateQueries({ queryKey: deviceKeys.jobs() });
  };
  const cancel = useMutation({
    mutationFn: cancelJob,
    onSuccess: done(t('devices.jobs.cancelled')),
  });
  const retry = useMutation({ mutationFn: retryJob, onSuccess: done(t('devices.jobs.retried')) });
  const consume = useMutation({
    mutationFn: consumeJob,
    onSuccess: done(t('devices.stock.retried')),
  });
  const manage = can(Permissions.devicesUpdate);
  const submit = can(Permissions.jobSubmit);

  function actions(job: Job): RowAction[] {
    const list: RowAction[] = [];
    if (manage && cancellable(job.status)) {
      list.push({
        id: 'cancel',
        label: t('devices.jobs.cancel'),
        destructive: true,
        onAction: async () => {
          const ok = await confirm({
            title: t('devices.jobs.cancelConfirm'),
            confirmLabel: t('devices.jobs.cancelJob'),
            destructive: true,
          });
          if (ok) cancel.mutate(job.id);
        },
      });
    }
    if (manage && retryable(job.status, job.type)) {
      list.push({
        id: 'retry',
        label: t('devices.jobs.retry'),
        onAction: () => retry.mutate(job.id),
      });
    }
    if (submit && (job.consumables ?? []).some((c) => c.status === 'failed')) {
      list.push({
        id: 'consume',
        label: t('devices.stock.retry'),
        onAction: () => consume.mutate(job.id),
      });
    }
    return list;
  }

  const columns: Column<Job>[] = [
    {
      id: 'job',
      header: t('devices.jobs.job'),
      isRowHeader: true,
      cell: (j) => (
        <span className="flex min-w-0 flex-col gap-1">
          <span className="font-medium text-primary">{t(`devices.jobTypes.${j.type}`)}</span>
          <span className="block max-w-48 truncate text-tertiary sm:max-w-80">
            {jobSummary(j, t)}
          </span>
          {(j.consumables ?? []).map((c) => (
            <StockState key={c.reference} line={c} />
          ))}
        </span>
      ),
    },
    {
      id: 'status',
      header: t('devices.fields.status'),
      cell: (j) => <DeviceStatusBadge kind="job" status={j.status} />,
    },
    ...(showDevice
      ? [
          {
            id: 'device',
            header: t('devices.jobs.device'),
            hideBelow: 'sm' as const,
            cell: (j: Job) =>
              j.device_id ? (
                <Link
                  to="/app/devices"
                  search={{ panel: 'device', id: j.device_id }}
                  className="font-semibold text-brand-secondary hover:underline"
                >
                  {t('devices.jobs.openDevice')}
                </Link>
              ) : (
                <span className="text-tertiary">{t('devices.jobs.unassigned')}</span>
              ),
          },
        ]
      : []),
    {
      id: 'created',
      header: t('devices.jobs.created'),
      hideBelow: 'md',
      cell: (j) => (
        <span className="flex flex-col">
          <span>{formatDateTime(j.created_at, i18n.language)}</span>
          {j.attempts ? (
            <span className="text-tertiary">
              {t('devices.jobs.attempts', { count: j.attempts })}
            </span>
          ) : null}
          {j.error && <span className="text-error-primary">{j.error}</span>}
        </span>
      ),
    },
  ];

  const error = cancel.error ?? retry.error ?? consume.error;
  return (
    <div className="flex flex-col gap-3">
      {error ? <ProblemAlert error={error} /> : null}
      <DataTable
        label={label}
        columns={columns}
        rows={query.data?.items}
        getRowId={(j) => j.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('devices.jobs.empty')} />}
        rowActions={manage || submit ? actions : undefined}
        pagination={pager.props(query.data?.next_cursor)}
      />
    </div>
  );
}
