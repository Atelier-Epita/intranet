import { useInfiniteQuery } from '@tanstack/react-query';
import { useNavigate, useSearch } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { listOrders, listTodo } from '../../api/orders';
import type { ProjectStatus } from '../../api/projectTypes';
import type { Page, PageParams } from '../../api/types';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { EmptyState } from '../../components/EmptyState';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Skeleton } from '../../components/Skeleton';
import { StatusBadge } from '../../components/StatusBadge';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { Permissions } from '../../lib/permissions';
import { ProjectFormModal } from '../projects/ProjectFormModal';
import { OrderPanel } from './OrderPanel';
import { useOrderPanel, useTodoPanel } from './overlays';
import { duration, orderKeys, Progress } from './shared';
import { TodoPanel } from './TodoPanel';

type View = 'todo' | 'orders';

const CARD =
  'flex w-full cursor-pointer flex-col gap-3 rounded-xl bg-primary p-4 text-left ring-1 ring-secondary outline-focus-ring ring-inset hover:bg-primary_hover focus-visible:outline-2';

/** Textile orders: what there is to do, then the progress of each order. */
export function OrdersPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const navigate = useNavigate();
  const view: View = useSearch({ strict: false }).view === 'orders' ? 'orders' : 'todo';
  const create = useRouteOverlay('order-new');
  const panel = useOrderPanel();
  const tabs: TabItem<View>[] = [
    { key: 'todo', label: t('orders.views.todo') },
    { key: 'orders', label: t('orders.views.orders') },
  ];
  return (
    <section aria-labelledby="orders-title" data-ui>
      <PageHeader
        titleId="orders-title"
        title={t('orders.title')}
        actions={
          can(Permissions.projectsCreate) && (
            <Button iconLeading={Plus} size="md" onPress={() => create.open()}>
              {t('orders.create')}
            </Button>
          )
        }
      />
      <Tabs
        label={t('orders.views.label')}
        tabs={tabs}
        value={view}
        onChange={(next) =>
          void navigate({ to: '/app/orders', search: next === 'orders' ? { view: next } : {} })
        }
        idPrefix="orders"
      />
      <div {...tabPanelProps('orders', view)} className="mt-4 outline-hidden">
        {view === 'todo' ? <TodoList /> : <OrderList />}
      </div>
      <TodoPanel />
      <OrderPanel />
      {create.isOpen && (
        <ProjectFormModal
          onClose={create.close}
          labels={{
            title: t('orders.create'),
            submit: t('orders.createSubmit'),
            created: (name) => t('orders.created', { name }),
          }}
          onSaved={(saved) =>
            panel.open({ id: saved.id, tab: 'setup', modal: undefined }, { replace: true })
          }
        />
      )}
    </section>
  );
}

/** A cursor-paginated grid of cards with a "show more" button. */
function Cards<T>({
  queryKey,
  fetch,
  empty,
  render,
}: {
  queryKey: readonly string[];
  fetch: (page: PageParams, signal: AbortSignal) => Promise<Page<T>>;
  empty: ReactNode;
  render: (item: T) => ReactNode;
}) {
  const { t } = useTranslation();
  const query = useInfiniteQuery({
    queryKey,
    queryFn: ({ pageParam, signal }) => fetch({ cursor: pageParam, limit: 24 }, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
  });
  if (query.isPending) return <Skeleton lines={6} />;
  if (query.isError) return <ProblemAlert error={query.error} onRetry={() => query.refetch()} />;
  const items = query.data.pages.flatMap((p) => p.items);
  if (!items.length) return empty;
  return (
    <div className="flex flex-col gap-4">
      <ul className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">{items.map(render)}</ul>
      {query.hasNextPage && (
        <Button
          color="secondary"
          className="self-center"
          isLoading={query.isFetchingNextPage}
          onPress={() => query.fetchNextPage()}
        >
          {t('orders.more')}
        </Button>
      )}
    </div>
  );
}

function TodoList() {
  const { t } = useTranslation();
  const panel = useTodoPanel();
  return (
    <Cards
      queryKey={orderKeys.todo()}
      fetch={listTodo}
      empty={<EmptyState title={t('orders.todo.empty')} description={t('orders.todo.emptyHint')} />}
      render={(g) => (
        <li key={g.operation_id} className="flex">
          <button
            type="button"
            className={CARD}
            onClick={() => panel.open({ id: g.project_id, operation: g.operation_id })}
          >
            <span className="flex items-start justify-between gap-3">
              <span className="min-w-0">
                <span className="block font-bold text-lg text-primary">{g.operation.label}</span>
                <span className="block text-secondary text-sm">
                  {[g.article, g.color].filter(Boolean).join(' ')}, {g.project_name}
                </span>
              </span>
              <span className="font-bold text-display-xs text-primary tabular-nums">
                {g.todo + g.failed}
              </span>
            </span>
            <span className="flex flex-wrap items-center gap-2">
              <StatusBadge dot={false} tone="brand">
                {t(`orders.techniques.${g.operation.technique}`)}
              </StatusBadge>
              <StatusBadge dot={false}>{t(`orders.zones.${g.operation.zone}`)}</StatusBadge>
              {g.mine > 0 && (
                <StatusBadge tone="blue">{t('orders.todo.mine', { count: g.mine })}</StatusBadge>
              )}
              {g.unprepared > 0 && (
                <StatusBadge tone="warning">
                  {t('orders.todo.unprepared', { count: g.unprepared })}
                </StatusBadge>
              )}
              {g.failed > 0 && (
                <StatusBadge tone="error">
                  {t('orders.todo.failed', { count: g.failed })}
                </StatusBadge>
              )}
              <span className="text-sm text-tertiary">{duration(g.remaining_minutes, t)}</span>
            </span>
          </button>
        </li>
      )}
    />
  );
}

function OrderList() {
  const { t } = useTranslation();
  const panel = useOrderPanel();
  return (
    <Cards
      queryKey={orderKeys.list()}
      fetch={listOrders}
      empty={<EmptyState title={t('orders.empty')} description={t('orders.emptyHint')} />}
      render={(row) => (
        <li key={row.project_id} className="flex">
          <button type="button" className={CARD} onClick={() => panel.open({ id: row.project_id })}>
            <span className="flex items-start justify-between gap-3">
              <span className="font-bold text-lg text-primary">{row.name}</span>
              <StatusBadge>{t(`projects.statuses.${row.status as ProjectStatus}`)}</StatusBadge>
            </span>
            <Progress counts={row} />
          </button>
        </li>
      )}
    />
  );
}
