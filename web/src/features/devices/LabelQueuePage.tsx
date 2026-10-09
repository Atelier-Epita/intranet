import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { JOB_STATUSES } from '../../api/deviceTypes';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { useSites } from '../members/queries';
import { DevicesNav } from './DevicesLayout';
import { JobsTable } from './JobsTable';

/** Pending statuses shown by default in the label print queue. */
export const PENDING = 'queued,delivered,running';

const ALL = 'all';

/** Label print queue: label jobs of the readable sites, filtered by site and status. */
export function LabelQueuePage() {
  const { t } = useTranslation();
  const sites = useSites();
  const [site, setSite] = useState('');
  const [status, setStatus] = useState(PENDING);
  return (
    <section aria-labelledby="labels-title" data-ui>
      <PageHeader
        titleId="labels-title"
        title={t('devices.labels.title')}
        description={t('devices.labels.hint')}
      />
      <DevicesNav />
      <FilterBar
        onReset={
          site || status !== PENDING
            ? () => {
                setSite('');
                setStatus(PENDING);
              }
            : undefined
        }
      >
        <SelectField
          label={t('devices.fields.site')}
          value={site || ALL}
          onChange={(s) => setSite(s === ALL ? '' : s)}
          options={[
            { id: ALL, label: t('devices.filters.all') },
            ...(sites.data ?? []).map((s) => ({ id: s.id, label: s.name })),
          ]}
        />
        <SelectField
          label={t('devices.fields.status')}
          value={status || ALL}
          onChange={(s) => setStatus(s === ALL ? '' : s)}
          options={[
            { id: PENDING, label: t('devices.labels.pending') },
            { id: ALL, label: t('devices.filters.all') },
            ...JOB_STATUSES.map((s) => ({ id: s, label: t(`devices.statuses.job.${s}`) })),
          ]}
        />
      </FilterBar>
      <JobsTable
        label={t('devices.labels.title')}
        filters={{ type: 'label', site: site || undefined, status: status || undefined }}
        showDevice
      />
    </section>
  );
}
