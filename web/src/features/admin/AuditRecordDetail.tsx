import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getAuditRecord } from '../../api/audit';
import { ApiError } from '../../api/client';
import { QueryState } from '../../app/QueryState';
import { DetailList } from '../../components/DetailList';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';

const KEYS = [
  'id',
  'service',
  'action',
  'outcome',
  'actor_kind',
  'actor_id',
  'owner_kind',
  'owner_id',
  'resource',
  'ip',
  'request_id',
  'trace_id',
] as const;

/** One record, verified against the immudb state (a 409 means it was tampered with). */
export function AuditRecordDetail({ id }: { id: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: ['audit', 'record', id],
    queryFn: ({ signal }) => getAuditRecord(id, signal),
    retry: false,
  });
  if (query.isError && query.error instanceof ApiError && query.error.status === 409) {
    return (
      <div
        role="alert"
        className="bg-error-primary ring-error_subtle flex flex-col gap-2 rounded-xl p-4 text-sm ring-1"
      >
        <StatusBadge tone="error">{t('audit.notVerified')}</StatusBadge>
        <p className="text-error-primary font-medium">{t('audit.tampered')}</p>
      </div>
    );
  }
  return (
    <QueryState query={query} lines={8}>
      {(r) => (
        <div className="flex flex-col gap-5">
          <p>
            <StatusBadge tone={r.verified ? 'success' : 'error'} size="md">
              {r.verified ? t('audit.verified') : t('audit.notVerified')}
            </StatusBadge>
          </p>
          <DetailList
            items={[
              { label: t('audit.fields.time'), value: formatDateTime(r.time, i18n.language) },
              ...KEYS.filter((k) => r[k]).map((k) => ({
                label: t(`audit.fields.${k}`),
                value: <code className="break-all">{String(r[k])}</code>,
                wide: k === 'resource',
              })),
              ...Object.entries(r.refs ?? {}).map(([k, v]) => ({
                label: k,
                value: <code className="break-all">{v}</code>,
              })),
            ]}
          />
        </div>
      )}
    </QueryState>
  );
}
