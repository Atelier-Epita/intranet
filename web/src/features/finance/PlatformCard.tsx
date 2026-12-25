import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getPlatformStatus, type PlatformStatus } from '../../api/eInvoicing';
import { QueryState } from '../../app/QueryState';
import { Card } from '../../components/Card';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { financeKeys } from './queries';
import { DetailList } from './ui';

/** Connection to the approved e-invoicing platform, configured on the server. */
export function PlatformCard() {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.platform(),
    queryFn: ({ signal }) => getPlatformStatus(signal),
  });
  return (
    <Card title={t('finance.eInvoicing.platform.title')} titleAs="h2">
      <QueryState query={query} lines={3}>
        {(s) => <Status status={s} />}
      </QueryState>
    </Card>
  );
}

function stateOf(
  s: PlatformStatus,
): [state: 'off' | 'waiting' | 'connected' | 'failing', StatusTone] {
  if (!s.configured) return ['off', 'gray'];
  if (!s.last_run_at) return ['waiting', 'brand'];
  return s.healthy ? ['connected', 'success'] : ['failing', 'error'];
}

function Status({ status: s }: { status: PlatformStatus }) {
  const { t, i18n } = useTranslation();
  const [state, tone] = stateOf(s);
  return (
    <div className="flex flex-col gap-4">
      <div>
        <StatusBadge tone={tone}>{t(`finance.eInvoicing.platform.${state}`)}</StatusBadge>
      </div>
      <p className="text-tertiary text-sm">{t(`finance.eInvoicing.platform.help.${state}`)}</p>
      {s.configured && (
        <DetailList
          items={[
            s.last_run_at && {
              label: t('finance.eInvoicing.platform.lastRun'),
              value: formatDateTime(s.last_run_at, i18n.language),
            },
            { label: t('finance.eInvoicing.platform.pending'), value: s.pending },
            { label: t('finance.eInvoicing.platform.rejected'), value: s.rejected },
          ]}
        />
      )}
    </div>
  );
}
