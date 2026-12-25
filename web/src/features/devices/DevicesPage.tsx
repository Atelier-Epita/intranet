import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listDevices } from '../../api/devices';
import {
  DEVICE_KINDS,
  DEVICE_STATUSES,
  type Device,
  type DeviceKind,
  type DeviceStatus,
} from '../../api/deviceTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { matchesQuery } from '../../components/NarrowSearch';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField, useSiteName } from '../common/SiteField';
import { DeviceStatusBadge, KindLabel } from './common';
import { DevicePanel } from './DevicePanel';
import { DevicesNav } from './DevicesNav';
import { useDevicePanel } from './overlays';
import { deviceKeys } from './queries';
import { RegisterModal } from './RegisterModal';

/** Registered devices of the readable sites, filtered by site, kind and status. */
export function DevicesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const siteName = useSiteName();
  const panel = useDevicePanel();
  const register = useRouteOverlay('device-new');
  const [site, setSite] = useUrlFilter('site');
  const [kind, setKind] = useUrlFilter('kind');
  const [status, setStatus] = useUrlFilter('status');
  const { text: search, setText: setSearch } = useUrlSearch({ minLength: 1 });
  const sort = useUrlSort('name');
  const list = usePagedList(
    deviceKeys.lists(),
    {
      site,
      kind: kind as DeviceKind | '',
      status: status as DeviceStatus | '',
      sort: sort.order,
    },
    listDevices,
  );
  // The API filters by site, kind and status; the search narrows the loaded page.
  const rows = list.query.data?.items.filter(
    (d) => !search.trim() || matchesQuery(`${d.name} ${d.model ?? ''}`, search),
  );
  const canCreate = can(Permissions.devicesCreate);

  const columns: Column<Device>[] = [
    {
      id: 'name',
      sortable: true,
      header: t('devices.fields.name'),
      isRowHeader: true,
      cell: (d) => (
        <span className="flex min-w-0 flex-col">
          <span className="block max-w-[max(10rem,30cqi)] truncate">{d.name}</span>
          {d.model && <span className="text-tertiary font-normal">{d.model}</span>}
        </span>
      ),
    },
    {
      id: 'status',
      sortable: true,
      header: t('devices.fields.status'),
      cell: (d) => <DeviceStatusBadge kind="device" status={d.status} />,
    },
    {
      id: 'kind',
      sortable: true,
      header: t('devices.fields.kind'),
      hideBelow: 'sm',
      cell: (d) => <KindLabel kind={d.kind} />,
    },
    {
      id: 'site',
      sortable: true,
      header: t('devices.fields.site'),
      hideBelow: 'md',
      cell: (d) => siteName(d.site_id),
    },
    {
      id: 'seen',
      sortable: true,
      header: t('devices.fields.lastSeen'),
      hideBelow: 'lg',
      cell: (d) =>
        d.last_seen_at ? formatDateTime(d.last_seen_at, i18n.language) : t('devices.neverSeen'),
    },
  ];

  return (
    <section aria-labelledby="devices-title" data-ui>
      <PageHeader
        titleId="devices-title"
        title={t('app.modules.devices')}
        actions={
          canCreate && (
            <Button iconLeading={Plus} size="md" onPress={() => register.open()}>
              {t('devices.register.action')}
            </Button>
          )
        }
      />
      <DevicesNav />
      <FilterBar
        search={{
          value: search,
          onChange: setSearch,
          label: t('devices.searchLabel'),
          placeholder: t('devices.searchPlaceholder'),
          count: rows?.length,
        }}
        onReset={
          site || kind || status || search
            ? () => {
                setSite('');
                setKind('');
                setStatus('');
                setSearch('');
              }
            : undefined
        }
      >
        <SiteField allowAll value={site} onChange={setSite} />
        <FilterSelect
          label={t('devices.fields.kind')}
          value={kind}
          onChange={setKind}
          options={DEVICE_KINDS.map((k) => ({ id: k, label: t(`devices.kinds.${k}`) }))}
        />
        <FilterSelect
          label={t('devices.fields.status')}
          value={status}
          onChange={setStatus}
          options={DEVICE_STATUSES.map((s) => ({
            id: s,
            label: t(`devices.statuses.device.${s}`),
          }))}
        />
      </FilterBar>
      <DataTable
        label={t('devices.sections.list')}
        columns={columns}
        {...list}
        {...sort.table}
        rows={rows}
        getRowId={(d) => d.id}
        empty={<EmptyState compact title={t('devices.empty')} />}
        onRowAction={(d) => panel.open({ id: d.id })}
      />
      <DevicePanel />
      {canCreate && register.isOpen && (
        <RegisterModal
          onClose={register.close}
          onOpenDevice={(id) => panel.open({ id, modal: undefined }, { replace: true })}
        />
      )}
    </section>
  );
}
