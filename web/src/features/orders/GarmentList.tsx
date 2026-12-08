import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listGarments, listOrders } from '../../api/orders';
import { type Garment, TECHNIQUES, type Technique } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { EmptyState } from '../../components/EmptyState';
import { SelectField, TextInput } from '../../components/form/fields';
import { Skeleton } from '../../components/Skeleton';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { GarmentRow } from './GarmentRow';
import { useGarmentPanel } from './overlays';
import { ReservationCard } from './ReservationCard';
import { orderKeys } from './shared';

const ALL = 'all';

/** What there is to do: the garment being worked on, then every garment left to pick. */
export function GarmentList() {
  const { t } = useTranslation();
  const panel = useGarmentPanel();
  const [search, setSearch] = useState('');
  const [technique, setTechnique] = useState<Technique | ''>('');
  const [project, setProject] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const filters = {
    q: q.length >= 2 ? q : undefined,
    technique: technique || undefined,
    project: project || undefined,
  };
  const running = useQuery({
    queryKey: [...orderKeys.list(), 'running'],
    queryFn: ({ signal }) => listOrders({ status: 'in_progress', limit: 100 }, signal),
  });
  const query = useInfiniteQuery({
    queryKey: [...orderKeys.garments(), filters],
    queryFn: ({ pageParam, signal }) =>
      listGarments({ ...filters, cursor: pageParam, limit: 30 }, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
  });
  const rows: Garment[] = query.data?.pages.flatMap((p) => p.items) ?? [];
  const orders = running.data?.items ?? [];
  const filtered = Boolean(filters.q || filters.technique || filters.project);

  return (
    <div className="flex flex-col gap-4">
      <ReservationCard />
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end">
        <div className="col-span-2 sm:col-span-1">
          <TextInput label={t('orders.garments.search')} value={search} onChange={setSearch} />
        </div>
        <SelectField
          label={t('orders.garments.technique')}
          value={technique || ALL}
          onChange={(v) => setTechnique(v === ALL ? '' : (v as Technique))}
          options={[
            { id: ALL, label: t('orders.garments.all') },
            ...TECHNIQUES.map((v) => ({ id: v, label: t(`orders.techniques.${v}`) })),
          ]}
        />
        {orders.length > 1 && (
          <SelectField
            label={t('orders.garments.order')}
            value={project || ALL}
            onChange={(v) => setProject(v === ALL ? '' : v)}
            options={[
              { id: ALL, label: t('orders.garments.allOrders') },
              ...orders.map((o) => ({ id: o.project_id, label: o.name })),
            ]}
          />
        )}
      </div>
      {query.isPending && <Skeleton lines={6} />}
      {query.isError && <ProblemAlert error={query.error} onRetry={() => query.refetch()} />}
      {query.data &&
        !rows.length &&
        (filtered ? (
          <EmptyState compact title={t('orders.garments.emptyFiltered')} />
        ) : (
          <EmptyState
            title={t('orders.garments.empty')}
            description={t('orders.garments.emptyHint')}
          />
        ))}
      {rows.length > 0 && (
        <ul className="divide-y divide-secondary overflow-hidden rounded-xl bg-primary ring-1 ring-secondary">
          {rows.map((g) => (
            <li key={g.id}>
              <GarmentRow garment={g} onOpen={() => panel.open({ id: g.project_id, item: g.id })} />
            </li>
          ))}
        </ul>
      )}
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
