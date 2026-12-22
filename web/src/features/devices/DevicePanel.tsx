import { useTranslation } from 'react-i18next';
import { getDevice } from '../../api/devices';
import type { Device, JobFilters } from '../../api/deviceTypes';
import { useSession } from '../../app/SessionContext';
import { DocSlideout } from '../../components/overlay/DocSlideout';
import { SectionHeader } from '../../components/SectionHeader';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { Permissions } from '../../lib/permissions';
import { DeviceStatusBadge } from './common';
import { DeviceEditModal } from './DeviceEditModal';
import { GenericJobModal, ManualLogModal } from './JobModals';
import { JobsTable } from './JobsTable';
import { LibraryTab } from './LibraryTab';
import { MoonrakerModal } from './MoonrakerModal';
import { useDeviceModal, useDevicePanel } from './overlays';
import { PrintsTab } from './PrintsTab';
import { AGENT_KINDS, deviceKeys, GENERIC_KINDS, LIBRARY_KINDS } from './queries';
import { StatusTab } from './StatusTab';

export type DeviceTab = 'status' | 'prints' | 'jobs' | 'logs' | 'library';

/** Tabs of a device, depending on its kind. */
export function deviceTabs(device: Pick<Device, 'kind'>): DeviceTab[] {
  const library = LIBRARY_KINDS.includes(device.kind);
  return [
    'status',
    ...(device.kind === 'printer_3d' ? (['prints'] as const) : []),
    ...(AGENT_KINDS.includes(device.kind) ? (['jobs'] as const) : []),
    ...(library ? (['logs', 'library'] as const) : []),
  ];
}

/** Device slide-out (`?panel=device&id=…&tab=…`), refreshed every 30 s. */
export function DevicePanel() {
  const { t } = useTranslation();
  const panel = useDevicePanel();
  return (
    <DocSlideout
      panel={panel}
      queryKey={deviceKeys.detail}
      load={getDevice}
      title={(d) => d?.name ?? t('devices.detailTitle')}
      status={(d) => <DeviceStatusBadge kind="device" status={d.status} />}
      refetchInterval={30_000}
    >
      {(d) => (
        <DeviceTabs
          device={d}
          tab={panel.get('tab')}
          onTab={(tab) => panel.open({ id: d.id, tab }, { replace: true })}
          onDeleted={panel.close}
        />
      )}
    </DocSlideout>
  );
}

interface DeviceTabsProps {
  device: Device;
  tab?: string;
  onTab: (tab: DeviceTab) => void;
  onDeleted: () => void;
}

function DeviceTabs({ device, tab, onTab, onDeleted }: DeviceTabsProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const edit = useDeviceModal('device-edit');
  const moonraker = useDeviceModal('device-moonraker');
  const log = useDeviceModal('device-log');
  const job = useDeviceModal('device-job');
  const update = can(Permissions.devicesUpdate);
  const submit = can(Permissions.jobSubmit);
  const tabs: TabItem<DeviceTab>[] = deviceTabs(device).map((key) => ({
    key,
    label: t(`devices.tabs.${key}`),
  }));
  const active = tabs.find((x) => x.key === tab)?.key ?? 'status';
  const prefix = `device-${device.id}`;
  return (
    <>
      <Tabs
        label={t('devices.tabs.label')}
        tabs={tabs}
        value={active}
        onChange={onTab}
        idPrefix={prefix}
      />
      <div {...tabPanelProps(prefix, active)} className="outline-hidden">
        {active === 'status' && <StatusTab device={device} onDeleted={onDeleted} />}
        {active === 'prints' && <PrintsTab device={device} />}
        {active === 'jobs' && (
          <JobsSection
            title={t('devices.jobs.title')}
            filters={{ device: device.id }}
            action={t('devices.generic.title')}
            onAction={submit && GENERIC_KINDS.includes(device.kind) ? job.open : undefined}
          />
        )}
        {active === 'logs' && (
          <JobsSection
            title={t('devices.tabs.logs')}
            filters={{ device: device.id, type: 'manual' }}
            action={t('devices.log.title')}
            onAction={submit ? log.open : undefined}
          />
        )}
        {active === 'library' && <LibraryTab device={device} />}
      </div>
      {update && edit.isOpen && <DeviceEditModal device={device} onClose={edit.close} />}
      {update && moonraker.isOpen && device.kind === 'printer_3d' && (
        <MoonrakerModal device={device} onClose={moonraker.close} />
      )}
      {submit && log.isOpen && LIBRARY_KINDS.includes(device.kind) && (
        <ManualLogModal device={device} onClose={log.close} />
      )}
      {submit && job.isOpen && GENERIC_KINDS.includes(device.kind) && (
        <GenericJobModal device={device} onClose={job.close} />
      )}
    </>
  );
}

interface JobsSectionProps {
  title: string;
  filters: JobFilters;
  /** Label of the button opening the form. */
  action: string;
  onAction?: () => void;
}

function JobsSection({ title, filters, action, onAction }: JobsSectionProps) {
  return (
    <section aria-labelledby="jobs-title">
      <SectionHeader
        title={title}
        titleId="jobs-title"
        addLabel={onAction && action}
        onAdd={() => onAction?.()}
      />
      <JobsTable label={title} filters={filters} />
    </section>
  );
}
