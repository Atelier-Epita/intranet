import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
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
import { SelectField } from '../../components/form/fields';
import { matchesQuery } from '../../components/NarrowSearch';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useSites } from '../members/queries';
import { DeviceStatusBadge, KindLabel } from './common';
import { DevicePanel } from './DevicePanel';
import { DevicesNav } from './DevicesLayout';
import { useDevicePanel } from './overlays';
import { deviceKeys, PAGE_SIZE } from './queries';
import { RegisterModal } from './RegisterModal';

const ALL = 'all';

/** Registered devices of the readable sites, filtered by site, kind and status. */
export function DevicesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const sites = useSites();
  const panel = useDevicePanel();
  const register = useRouteOverlay('device-new');
  const [site, setSite] = useState('');
  const [kind, setKind] = useState<DeviceKind | ''>('');
  const [status, setStatus] = useState<DeviceStatus | ''>('');
  const [search, setSearch] = useState('');
  const pager = useCursorPagination(`${site}|${kind}|${status}`);
  const query = useQuery({
    queryKey: [...deviceKeys.lists(), site, kind, status, pager.cursor],
    queryFn: ({ signal }) =>
      listDevices({ site, kind, status, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  const siteName = (id: string) => sites.data?.find((s) => s.id === id)?.name ?? id;
  // The API filters by site, kind and status; the search narrows the loaded page.
  const rows = query.data?.items.filter(
    (d) => !search.trim() || matchesQuery(`${d.name} ${d.model ?? ''}`, search),
  );
  const canCreate = can(Permissions.devicesCreate);

  const columns: Column<Device>[] = [
    {
      id: 'name',
      header: t('devices.fields.name'),
      isRowHeader: true,
      cell: (d) => (
        <span className="flex min-w-0 flex-col">
          <span className="block max-w-40 truncate sm:max-w-72">{d.name}</span>
          {d.model && <span className="font-normal text-tertiary">{d.model}</span>}
        </span>
      ),
    },
    {
      id: 'status',
      header: t('devices.fields.status'),
      cell: (d) => <DeviceStatusBadge kind="device" status={d.status} />,
    },
    {
      id: 'kind',
      header: t('devices.fields.kind'),
      hideBelow: 'sm',
      cell: (d) => <KindLabel kind={d.kind} />,
    },
    {
      id: 'site',
      header: t('devices.fields.site'),
      hideBelow: 'md',
      cell: (d) => siteName(d.site_id),
    },
    {
      id: 'seen',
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
          label={t('devices.fields.kind')}
          value={kind || ALL}
          onChange={(k) => setKind(k === ALL ? '' : (k as DeviceKind))}
          options={[
            { id: ALL, label: t('devices.filters.all') },
            ...DEVICE_KINDS.map((k) => ({ id: k, label: t(`devices.kinds.${k}`) })),
          ]}
        />
        <SelectField
          label={t('devices.fields.status')}
          value={status || ALL}
          onChange={(s) => setStatus(s === ALL ? '' : (s as DeviceStatus))}
          options={[
            { id: ALL, label: t('devices.filters.all') },
            ...DEVICE_STATUSES.map((s) => ({ id: s, label: t(`devices.statuses.device.${s}`) })),
          ]}
        />
      </FilterBar>
      <DataTable
        label={t('devices.sections.list')}
        columns={columns}
        rows={rows}
        getRowId={(d) => d.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('devices.empty')} />}
        onRowAction={(d) => panel.open({ id: d.id })}
        pagination={pager.props(query.data?.next_cursor)}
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
