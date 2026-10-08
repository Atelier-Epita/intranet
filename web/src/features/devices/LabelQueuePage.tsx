import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { JOB_STATUSES } from '../../api/deviceTypes';
import { useSites } from '../members/queries';
import { FilterSelect } from './FilterSelect';
import { JobsList } from './JobsList';

/** Pending statuses shown by default in the label print queue. */
export const PENDING = 'queued,delivered,running';

/** Label print queue: label jobs of the readable sites, filtered by site and status. */
export function LabelQueuePage() {
  const { t } = useTranslation();
  const sites = useSites();
  const [site, setSite] = useState('');
  const [status, setStatus] = useState(PENDING);
  return (
    <section aria-labelledby="labels-title">
      <h2 id="labels-title">{t('devices.labels.title')}</h2>
      <p className="muted hint">{t('devices.labels.hint')}</p>
      <div className="toolbar">
        <FilterSelect
          label={t('devices.fields.site')}
          value={site}
          onChange={setSite}
          options={(sites.data ?? []).map((s) => ({ value: s.id, label: s.name }))}
        />
        <FilterSelect
          label={t('devices.fields.status')}
          value={status}
          onChange={setStatus}
          options={[
            { value: PENDING, label: t('devices.labels.pending') },
            ...JOB_STATUSES.map((s) => ({ value: s, label: t(`devices.statuses.job.${s}`) })),
          ]}
        />
      </div>
      <JobsList
        filters={{ type: 'label', site: site || undefined, status: status || undefined }}
        showDevice
      />
    </section>
  );
}
