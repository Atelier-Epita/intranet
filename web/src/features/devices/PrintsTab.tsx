import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { consumePrint, listPrints } from '../../api/devices';
import { type Device, PRINT_STATUSES, type Print, type PrintStatus } from '../../api/deviceTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField, ToggleField } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { MemberName } from '../projects/MemberName';
import { AttributionModal } from './AttributionModal';
import { DeviceStatusBadge, SectionTitle, StockState } from './common';
import { useDeviceModal } from './overlays';
import { deviceKeys, PAGE_SIZE } from './queries';

const ALL = 'all';

/** Prints of a 3D printer, newest first, with their attribution. */
export function PrintsTab({ device }: { device: Device }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const attribution = useDeviceModal('device-attribution');
  const [status, setStatus] = useState<PrintStatus | ''>('');
  const [unattributed, setUnattributed] = useState(false);
  const pager = useCursorPagination(`${status}|${unattributed}`);
  const query = useQuery({
    queryKey: [...deviceKeys.prints(device.id), status, unattributed, pager.cursor],
    queryFn: ({ signal }) =>
      listPrints(
        device.id,
        { status, unattributed, cursor: pager.cursor, limit: PAGE_SIZE },
        signal,
      ),
    placeholderData: keepPreviousData,
  });
  const consume = useMutation({
    mutationFn: consumePrint,
    onSuccess: () => {
      toast.success(t('devices.stock.retried'));
      void client.invalidateQueries({ queryKey: deviceKeys.prints(device.id) });
    },
  });
  const submit = can(Permissions.jobSubmit);
  const selected = query.data?.items.find((p) => p.id === attribution.id);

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
          <span className="block max-w-44 truncate sm:max-w-72">{p.filename}</span>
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
              <Link
                to="/app/projects"
                search={{ panel: 'project', id: p.project_id }}
                className="font-semibold text-brand-secondary hover:underline"
              >
                {t('devices.prints.project')}
              </Link>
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
      <SectionTitle id="prints-title" title={t('devices.prints.title')} />
      <FilterBar>
        <SelectField
          label={t('devices.fields.status')}
          value={status || ALL}
          onChange={(s) => setStatus(s === ALL ? '' : (s as PrintStatus))}
          options={[
            { id: ALL, label: t('devices.filters.all') },
            ...PRINT_STATUSES.map((s) => ({ id: s, label: t(`devices.statuses.print.${s}`) })),
          ]}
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
        rows={query.data?.items}
        getRowId={(p) => p.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('devices.prints.empty')} />}
        onRowAction={submit ? (p) => attribution.open({ sub: p.id }) : undefined}
        rowActions={submit ? actions : undefined}
        pagination={pager.props(query.data?.next_cursor)}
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
