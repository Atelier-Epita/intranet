import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getDevice } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { KindLabel, StatusBadge } from './common';
import { DeviceSettings } from './DeviceSettings';
import { FileLibrary } from './FileLibrary';
import { GenericJobForm } from './GenericJobForm';
import { JobsList } from './JobsList';
import { ManualLogForm } from './ManualLogForm';
import { PrinterPanel } from './PrinterPanel';
import { deviceKeys, GENERIC_KINDS, LIBRARY_KINDS } from './queries';

/** Device detail: status, kind specific panels, jobs and settings. */
export function DeviceDetailPage({ deviceId }: { deviceId: string }) {
  const query = useQuery({
    queryKey: deviceKeys.detail(deviceId),
    queryFn: ({ signal }) => getDevice(deviceId, signal),
    refetchInterval: 30_000,
  });
  return (
    <QueryState query={query} lines={6}>
      {(device) => <DeviceView device={device} />}
    </QueryState>
  );
}

function DeviceView({ device }: { device: Device }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const submit = can(Permissions.jobSubmit);
  const metadata = Object.entries(device.metadata ?? {});
  return (
    <section aria-labelledby="device-title">
      <p className="breadcrumb">
        <Link to="/app/devices">{t('devices.sections.list')}</Link>
      </p>
      <div className="page-header">
        <h2 id="device-title">{device.name}</h2>
        <StatusBadge kind="device" status={device.status} />
      </div>
      <dl className="dl">
        <dt>{t('devices.fields.kind')}</dt>
        <dd>
          <KindLabel kind={device.kind} />
        </dd>
        <dt>{t('devices.fields.site')}</dt>
        <dd>{device.site_id}</dd>
        {device.model && (
          <>
            <dt>{t('devices.fields.model')}</dt>
            <dd>{device.model}</dd>
          </>
        )}
        <dt>{t('devices.fields.lastSeen')}</dt>
        <dd>
          {device.last_seen_at
            ? formatDateTime(device.last_seen_at, i18n.language)
            : t('devices.neverSeen')}
        </dd>
        {metadata.map(([k, v]) => (
          <div key={k} className="dl-row">
            <dt>
              <code>{k}</code>
            </dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      {device.kind === 'printer_3d' && <PrinterPanel device={device} />}
      {LIBRARY_KINDS.includes(device.kind) && <FileLibrary device={device} />}
      {LIBRARY_KINDS.includes(device.kind) && submit && <ManualLogForm device={device} />}
      {GENERIC_KINDS.includes(device.kind) && submit && <GenericJobForm device={device} />}
      {device.kind !== 'printer_3d' && (
        <section aria-labelledby="jobs-title">
          <h3 id="jobs-title">{t('devices.jobs.title')}</h3>
          <JobsList filters={{ device: device.id }} />
        </section>
      )}
      <DeviceSettings key={device.version} device={device} />
    </section>
  );
}
