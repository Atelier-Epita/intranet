import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSearch } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getItemByCode, getProgress, listItems } from '../../api/salesProduction';
import { ITEM_STATUSES, type ProductionItem } from '../../api/salesProductionTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions as P } from '../../lib/permissions';
import { usePagedList } from '../finance/usePagedList';
import { salesKeys } from './access';
import { DesignsPanel } from './DesignsPanel';
import { ItemPanel } from './ItemPanel';
import { GroupModal, PrintModal } from './ProductionDialogs';
import { PurchasesPanel } from './PurchasesPanel';
import { ItemStatusBadge, itemTitle, taskCount } from './productionUi';

const ALL = 'all';

/** Progress bar and task counters of an order. */
function Progress({ order }: { order: string }) {
  const { t } = useTranslation();
  const progress = useQuery({
    queryKey: salesKeys.progress(order),
    queryFn: ({ signal }) => getProgress({ order }, signal),
  });
  const p = progress.data;
  if (!p) return null;
  return (
    <div className="mb-4 flex flex-col gap-1" data-ui>
      <div className="flex justify-between text-secondary text-sm">
        <span>{t('sales.production.progress', { done: p.done, items: p.items })}</span>
        <span>{p.percent}%</span>
      </div>
      <div
        role="progressbar"
        aria-label={t('sales.production.progressLabel')}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={p.percent}
        className="h-2 overflow-hidden rounded-full bg-secondary"
      >
        <div className="h-full bg-brand-solid" style={{ width: `${p.percent}%` }} />
      </div>
      <p className="text-tertiary text-xs">
        {t('sales.production.taskCounts', {
          todo: p.tasks.todo ?? 0,
          progress: p.tasks.in_progress ?? 0,
          done: p.tasks.done ?? 0,
        })}
      </p>
    </div>
  );
}

/** Production items: scan or type a code, filter, group items, print labels, open an item. */
export function ProductionPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const panel = useRouteOverlay('item', { param: 'panel' });
  const dialog = useRouteOverlay('production-dialog', { idKey: 'doc' });
  const designsPanel = useRouteOverlay('designs', { param: 'panel' });
  const purchasesPanel = useRouteOverlay('purchases', { param: 'panel' });
  const { order } = useSearch({ strict: false }) as { order?: string };
  const [status, setStatus] = useState('');
  const [roots, setRoots] = useState(false);
  const [code, setCode] = useState('');
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const filters = { order, status: status || undefined, roots: roots || undefined };
  const { query, pagination } = usePagedList(salesKeys.items(), filters, listItems);
  const scan = useMutation({
    mutationFn: (value: string) => getItemByCode(value.trim()),
    onSuccess: (item) => {
      setCode('');
      panel.open({ id: item.id });
    },
  });
  const refresh = () => {
    setSelected(new Set());
    void client.invalidateQueries({ queryKey: salesKeys.items() });
  };
  const columns = useColumns();
  const orderId = order ?? query.data?.items[0]?.order_id;
  const canGroup = can(P.salesItemUpdate) && Boolean(order) && selected.size > 1;

  function submit(e: FormEvent) {
    e.preventDefault();
    if (code.trim()) scan.mutate(code);
  }

  return (
    <section aria-labelledby="production-title" data-ui>
      <PageHeader
        titleId="production-title"
        title={t('sales.sections.production')}
        actions={
          <>
            {canGroup && (
              <Button color="secondary" onPress={() => dialog.open({ doc: 'group' })}>
                {t('sales.production.group')}
              </Button>
            )}
            {can(P.salesItemUpdate) && order && (
              <Button color="secondary" onPress={() => designsPanel.open()}>
                {t('sales.designs.open')}
              </Button>
            )}
            {can(P.salesDashboardRead) && order && (
              <Button color="secondary" onPress={() => purchasesPanel.open()}>
                {t('sales.purchases.open')}
              </Button>
            )}
            {can(P.salesItemPrint) && orderId && (
              <Button color="secondary" onPress={() => dialog.open({ doc: 'print' })}>
                {t('sales.production.print')}
              </Button>
            )}
          </>
        }
      />
      <form onSubmit={submit} className="mb-4 flex max-w-md items-end gap-2">
        <div className="min-w-0 flex-1">
          <TextInput
            label={t('sales.production.scan')}
            placeholder="P-XXXXXXXX"
            value={code}
            onChange={setCode}
            autoComplete="off"
          />
        </div>
        <Button type="submit" color="secondary" isLoading={scan.isPending}>
          {t('sales.production.find')}
        </Button>
      </form>
      {scan.isError && <ProblemAlert error={scan.error} />}
      {order && <Progress order={order} />}
      <FilterBar
        onReset={
          status || roots
            ? () => {
                setStatus('');
                setRoots(false);
              }
            : undefined
        }
      >
        <SelectField
          label={t('sales.orders.fields.status')}
          value={status || ALL}
          onChange={(s) => setStatus(s === ALL ? '' : s)}
          options={[
            { id: ALL, label: t('sales.all') },
            ...ITEM_STATUSES.map((s) => ({
              id: s,
              label: t(`sales.production.itemStatuses.${s}`),
            })),
          ]}
        />
        <CheckboxField label={t('sales.production.roots')} checked={roots} onChange={setRoots} />
      </FilterBar>
      <DataTable<ProductionItem>
        label={t('sales.sections.production')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(i) => i.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={<EmptyState compact title={t('sales.production.empty')} />}
        onRowAction={(i) => panel.open({ id: i.id })}
        selectedIds={order ? selected : undefined}
        onSelectionChange={order ? setSelected : undefined}
        pagination={pagination}
      />
      <ItemPanel />
      {order && <DesignsPanel order={order} selected={[...selected]} />}
      {order && <PurchasesPanel order={order} />}
      {dialog.isOpen && dialog.id === 'group' && order && (
        <GroupModal order={order} itemIds={[...selected]} onClose={dialog.close} onDone={refresh} />
      )}
      {dialog.isOpen && dialog.id === 'print' && orderId && (
        <PrintModal
          order={orderId}
          itemIds={[...selected]}
          onClose={dialog.close}
          onDone={refresh}
        />
      )}
    </section>
  );
}

function useColumns(): Column<ProductionItem>[] {
  const { t } = useTranslation();
  return [
    {
      id: 'code',
      header: t('sales.production.code'),
      isRowHeader: true,
      cell: (i) => <code className="font-medium text-sm">{i.code}</code>,
    },
    {
      id: 'name',
      header: t('sales.production.item'),
      cell: (i) => (
        <span className="flex flex-col">
          <span>{itemTitle(i)}</span>
          {Object.keys(i.attributes).length > 0 && (
            <span className="text-tertiary text-xs">{Object.values(i.attributes).join(' · ')}</span>
          )}
        </span>
      ),
    },
    {
      id: 'tasks',
      header: t('sales.production.tasks'),
      hideBelow: 'sm',
      className: 'tabular-nums',
      cell: (i) => taskCount(i),
    },
    {
      id: 'status',
      header: t('sales.orders.fields.status'),
      cell: (i) => <ItemStatusBadge status={i.status} />,
    },
  ];
}
