import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { consumePrint, listPrints } from '../../api/devices';
import { type Device, PRINT_STATUSES, type Print, type PrintStatus } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { ToggleField } from '../../components/form/fields';
import { SectionHeader } from '../../components/SectionHeader';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { FilterSelect } from '../common/FilterSelect';
import { ResourceLink } from '../hovercard/HoverCard';
import { MemberName } from '../projects/MemberName';
import { AttributionModal } from './AttributionModal';
import { DeviceStatusBadge, StockState } from './common';
import { useDeviceModal } from './overlays';
import { deviceKeys } from './queries';

/** Prints of a 3D printer, newest first, with their attribution. */
export function PrintsTab({ device }: { device: Device }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const attribution = useDeviceModal('device-attribution');
  const [status, setStatus] = useState('');
  const [unattributed, setUnattributed] = useState(false);
  const list = usePagedList(
    deviceKeys.prints(device.id),
    { status: status as PrintStatus | '', unattributed },
    (params, signal) => listPrints(device.id, params, signal),
  );
  const consume = useMutation({
    mutationFn: consumePrint,
    onSuccess: () => {
      toast.success(t('devices.stock.retried'));
      void client.invalidateQueries({ queryKey: deviceKeys.prints(device.id) });
    },
  });
  const submit = can(Permissions.jobSubmit);
  const selected = list.query.data?.items.find((p) => p.id === attribution.id);

  function actions(p: Print): RowAction[] {
    if (!submit) return [];
    return [
      {
        id: 'attribute',
        label: t('devices.prints.attribute'),
        onAction: () => attribution.open({ sub: p.id }),
      },
      ...(p.stock?.status === 'failed'
        ? [{ id: 'consume', label: t('devices.stock.retry'), onAction: () => consume.mutate(p.id) }]
        : []),
    ];
  }

  const columns: Column<Print>[] = [
    {
      id: 'file',
      header: t('devices.prints.file'),
      isRowHeader: true,
      cell: (p) => (
        <span className="flex min-w-0 flex-col gap-1">
          <span className="block max-w-[max(11rem,30cqi)] truncate">{p.filename}</span>
          {p.filament_used_mm !== undefined && (
            <span className="font-normal text-tertiary">
              {t('devices.prints.filament', { m: (p.filament_used_mm / 1000).toFixed(2) })}
            </span>
          )}
          {p.stock && <StockState line={p.stock} />}
        </span>
      ),
    },
    {
      id: 'status',
      header: t('devices.fields.status'),
      cell: (p) => <DeviceStatusBadge kind="print" status={p.status} />,
    },
    {
      id: 'attribution',
      header: t('devices.prints.attribution'),
      hideBelow: 'sm',
      cell: (p) =>
        p.user_id || p.project_id ? (
          <span className="flex flex-col">
            {p.user_id && <MemberName id={p.user_id} />}
            {p.project_id && (
              <ResourceLink
                kind="project"
                id={p.project_id}
                className="font-semibold text-brand-secondary hover:underline"
              />
            )}
          </span>
        ) : (
          <span className="text-tertiary">{t('devices.prints.notAttributed')}</span>
        ),
    },
    {
      id: 'started',
      header: t('devices.prints.started'),
      hideBelow: 'md',
      cell: (p) => (p.started_at ? formatDateTime(p.started_at, i18n.language) : '—'),
    },
  ];

  return (
    <section aria-labelledby="prints-title">
      <SectionHeader titleId="prints-title" title={t('devices.prints.title')} />
      <FilterBar>
        <FilterSelect
          label={t('devices.fields.status')}
          value={status}
          onChange={setStatus}
          options={PRINT_STATUSES.map((s) => ({ id: s, label: t(`devices.statuses.print.${s}`) }))}
        />
        <ToggleField
          label={t('devices.prints.unattributed')}
          checked={unattributed}
          onChange={setUnattributed}
        />
      </FilterBar>
      {consume.isError && <ProblemAlert error={consume.error} />}
      <DataTable
        label={t('devices.prints.title')}
        columns={columns}
        {...list}
        getRowId={(p) => p.id}
        empty={<EmptyState compact title={t('devices.prints.empty')} />}
        onRowAction={submit ? (p) => attribution.open({ sub: p.id }) : undefined}
        rowActions={submit ? actions : undefined}
      />
      {submit && attribution.isOpen && attribution.id && (
        <AttributionModal
          key={attribution.id}
          device={device}
          printId={attribution.id}
          initial={selected}
          onClose={attribution.close}
        />
      )}
    </section>
  );
}
