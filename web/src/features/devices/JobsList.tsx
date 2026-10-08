import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { cancelJob, consumeJob, listJobs, retryJob } from '../../api/devices';
import type { Job, JobFilters } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { StatusBadge, StockState } from './common';
import { cancellable, deviceKeys, PAGE_SIZE, retryable } from './queries';

/** Short description of a job payload (label code and copies, notes). */
export function jobSummary(job: Job, t: (key: string, opts?: Record<string, unknown>) => string) {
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

export interface JobsListProps {
  filters: JobFilters;
  /** Shows a link to the device of each job (queue view). */
  showDevice?: boolean;
}

/** Jobs, newest first, with cancel / retry / stock retry actions. */
export function JobsList({ filters, showDevice }: JobsListProps) {
  const { t } = useTranslation();
  const resetKey = JSON.stringify(filters);
  const pager = useCursorPagination(resetKey);
  const query = useQuery({
    queryKey: [...deviceKeys.jobs(), resetKey, pager.cursor],
    queryFn: ({ signal }) =>
      listJobs({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <QueryState query={query} lines={4}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('devices.jobs.empty')}</p>
        ) : (
          <>
            <ul className="list-plain">
              {page.items.map((j) => (
                <JobItem key={j.id} job={j} showDevice={showDevice} />
              ))}
            </ul>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )
      }
    </QueryState>
  );
}

function JobItem({ job, showDevice }: { job: Job; showDevice?: boolean }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: deviceKeys.jobs() });
  const cancel = useMutation({ mutationFn: () => cancelJob(job.id), onSuccess: refresh });
  const retry = useMutation({ mutationFn: () => retryJob(job.id), onSuccess: refresh });
  const consume = useMutation({ mutationFn: () => consumeJob(job.id), onSuccess: refresh });
  const manage = can(Permissions.devicesUpdate);
  const failedStock = (job.consumables ?? []).some((c) => c.status === 'failed');
  const error = cancel.error ?? retry.error ?? consume.error;
  return (
    <li>
      <div>
        <p>
          <StatusBadge kind="job" status={job.status} />{' '}
          <strong>{t(`devices.jobTypes.${job.type}`)}</strong> {jobSummary(job, t as never)}
        </p>
        <p className="muted hint">
          {formatDateTime(job.created_at, i18n.language)}
          {showDevice &&
            (job.device_id ? (
              <>
                {' · '}
                <Link to="/app/devices/$deviceId" params={{ deviceId: job.device_id }}>
                  {t('devices.jobs.device')}
                </Link>
              </>
            ) : (
              ` · ${t('devices.jobs.unassigned')}`
            ))}
          {job.attempts ? ` · ${t('devices.jobs.attempts', { count: job.attempts })}` : ''}
          {job.error && ` · ${job.error}`}
        </p>
        {(job.consumables ?? []).map((c) => (
          <p key={c.reference} className="hint">
            <StockState line={c} />
          </p>
        ))}
        {error ? <ProblemAlert error={error} /> : null}
      </div>
      <span className="actions">
        {manage && cancellable(job.status) && (
          <button
            type="button"
            className="button button-small"
            disabled={cancel.isPending}
            onClick={() => cancel.mutate()}
          >
            {t('devices.jobs.cancel')}
          </button>
        )}
        {manage && retryable(job.status, job.type) && (
          <button
            type="button"
            className="button button-small"
            disabled={retry.isPending}
            onClick={() => retry.mutate()}
          >
            {t('devices.jobs.retry')}
          </button>
        )}
        {failedStock && can(Permissions.jobSubmit) && (
          <button
            type="button"
            className="button button-small"
            disabled={consume.isPending}
            onClick={() => consume.mutate()}
          >
            {t('devices.stock.retry')}
          </button>
        )}
      </span>
    </li>
  );
}
