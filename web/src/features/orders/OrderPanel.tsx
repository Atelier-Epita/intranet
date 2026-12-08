import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { getOrder } from '../../api/orders';
import type { OrderSummary } from '../../api/orderTypes';
import { changeProjectStatus } from '../../api/projects';
import type { ProjectStatus } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { ItemsTab } from './ItemsTab';
import { useOrderPanel } from './overlays';
import { SetupTab } from './SetupTab';
import { StatsTab } from './StatsTab';
import { orderKeys, Progress } from './shared';

type Tab = 'progress' | 'items' | 'stats' | 'setup';

/** Order slide-out: progress, garments and (for managers) the setup. */
export function OrderPanel() {
  const { t } = useTranslation();
  const panel = useOrderPanel();
  const id = panel.id ?? '';
  const open = panel.isOpen && id !== '';
  const query = useQuery({
    queryKey: orderKeys.detail(id),
    queryFn: ({ signal }) => getOrder(id, signal),
    enabled: open,
  });
  return (
    <AppSlideout
      isOpen={open}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={query.data?.name ?? t('orders.detail')}
      description={query.data && t(`projects.statuses.${query.data.status as ProjectStatus}`)}
    >
      <QueryState query={query} lines={8}>
        {(order) => (
          <Content
            id={id}
            order={order}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id, tab }, { replace: true })}
          />
        )}
      </QueryState>
    </AppSlideout>
  );
}

function Content({
  id,
  order,
  tab,
  onTab,
}: {
  id: string;
  order: OrderSummary;
  tab?: string;
  onTab: (tab: Tab) => void;
}) {
  const { t } = useTranslation();
  const keys: Tab[] = [
    'progress',
    'items',
    ...(order.capabilities.manage ? (['stats', 'setup'] as const) : []),
  ];
  const tabs: TabItem<Tab>[] = keys.map((key) => ({ key, label: t(`orders.tabs.${key}`) }));
  const active = keys.find((k) => k === tab) ?? 'progress';
  const prefix = `order-${id}`;
  return (
    <>
      <Start id={id} order={order} />
      <Tabs
        label={t('orders.tabs.label')}
        tabs={tabs}
        value={active}
        onChange={onTab}
        idPrefix={prefix}
      />
      <div {...tabPanelProps(prefix, active)} className="mt-4 outline-hidden">
        {active === 'progress' && <ProgressTab order={order} />}
        {active === 'items' && <ItemsTab id={id} order={order} />}
        {active === 'stats' && <StatsTab id={id} order={order} />}
        {active === 'setup' && <SetupTab id={id} order={order} />}
      </div>
    </>
  );
}

/** Production only runs on a project in progress. */
function Start({ id, order }: { id: string; order: OrderSummary }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const start = useMutation({
    mutationFn: () => changeProjectStatus(id, 'in_progress'),
    onSuccess: () => client.invalidateQueries({ queryKey: orderKeys.all }),
  });
  if (!order.capabilities.manage || !['draft', 'quoted'].includes(order.status)) return null;
  return (
    <div className="mb-4 flex flex-col gap-3 rounded-xl bg-secondary p-4">
      <p className="text-md text-primary">{t('orders.notStarted')}</p>
      {start.isError && <ProblemAlert error={start.error} />}
      <Button
        className="self-start"
        isLoading={start.isPending}
        isDisabled={!order.articles.length}
        onPress={() => start.mutate()}
      >
        {t('orders.start')}
      </Button>
    </div>
  );
}

function ProgressTab({ order }: { order: OrderSummary }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-6">
      <Progress counts={order.total} />
      <dl className="grid grid-cols-3 gap-3">
        {(['finished', 'given', 'failed'] as const).map((s) => (
          <div key={s} className="rounded-xl p-3 ring-1 ring-secondary ring-inset">
            <dt className="text-sm text-tertiary">{t(`orders.itemStatuses.${s}`)}</dt>
            <dd className="font-bold text-display-xs text-primary tabular-nums">
              {order.items[s] ?? 0}
            </dd>
          </div>
        ))}
      </dl>
      {order.articles.map((a) => (
        <section key={a.id} className="flex flex-col gap-3">
          <h3 className="font-semibold text-md text-primary">
            {[a.label, a.color].filter(Boolean).join(' ')}
          </h3>
          {a.operations.map((o) => {
            const counts = order.operations.find((p) => p.operation_id === o.id);
            return (
              <div key={o.id}>
                <p className="mb-1 text-primary text-sm">{o.label}</p>
                {counts ? (
                  <Progress counts={counts} />
                ) : (
                  <p className="text-sm text-tertiary">{t('orders.noTask')}</p>
                )}
              </div>
            );
          })}
        </section>
      ))}
    </div>
  );
}
