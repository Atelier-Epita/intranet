import { useTranslation } from 'react-i18next';
import { JOB_STATUSES } from '../../api/deviceTypes';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { useUrlFilter } from '../../lib/useUrlFilters';
import { SiteField } from '../common/SiteField';
import { DevicesNav } from './DevicesNav';
import { JobsTable } from './JobsTable';

/** Pending statuses shown by default in the label print queue. */
const PENDING = 'queued,delivered,running';

const ALL = 'all';

/** Label print queue: label jobs of the readable sites, filtered by site and status. */
export function LabelQueuePage() {
  const { t } = useTranslation();
  const [site, setSite] = useUrlFilter('site');
  const [status, setStatus] = useUrlFilter('status', PENDING);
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
        <SiteField allowAll value={site} onChange={setSite} />
        <SelectField
          label={t('devices.fields.status')}
          value={status || ALL}
          onChange={(s) => setStatus(s === ALL ? '' : s)}
          options={[
            { id: PENDING, label: t('devices.labels.pending') },
            { id: ALL, label: t('ui.filters.all') },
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
