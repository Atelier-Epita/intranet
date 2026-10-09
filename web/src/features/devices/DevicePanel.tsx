import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { getDevice } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { Permissions } from '../../lib/permissions';
import { DeviceStatusBadge, SectionTitle } from './common';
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
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: deviceKeys.detail(id),
    queryFn: ({ signal }) => getDevice(id, signal),
    enabled: panel.isOpen && id !== '',
    refetchInterval: 30_000,
  });
  const device = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={device?.name ?? t('devices.detailTitle')}
      description={device && <DeviceStatusBadge kind="device" status={device.status} />}
    >
      <QueryState query={query} lines={8}>
        {(d) => (
          <DeviceTabs
            device={d}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id: d.id, tab }, { replace: true })}
            onDeleted={panel.close}
          />
        )}
      </QueryState>
    </AppSlideout>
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
          <section aria-labelledby="jobs-title">
            <SectionTitle id="jobs-title" title={t('devices.jobs.title')}>
              {submit && GENERIC_KINDS.includes(device.kind) && (
                <Button color="secondary" size="sm" iconLeading={Plus} onPress={() => job.open()}>
                  {t('devices.generic.title')}
                </Button>
              )}
            </SectionTitle>
            <JobsTable label={t('devices.jobs.title')} filters={{ device: device.id }} />
          </section>
        )}
        {active === 'logs' && (
          <section aria-labelledby="logs-title">
            <SectionTitle id="logs-title" title={t('devices.tabs.logs')}>
              {submit && (
                <Button color="secondary" size="sm" iconLeading={Plus} onPress={() => log.open()}>
                  {t('devices.log.title')}
                </Button>
              )}
            </SectionTitle>
            <JobsTable
              label={t('devices.tabs.logs')}
              filters={{ device: device.id, type: 'manual' }}
            />
          </section>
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
