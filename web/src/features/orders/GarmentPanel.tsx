import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getGarment, releaseItem, reserveItem } from '../../api/orders';
import type { Garment } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { SizeTag } from './GarmentRow';
import { EventList, EventUser } from './History';
import { MarkingCard } from './MarkingCard';
import { useGarmentPanel } from './overlays';
import { useReservation } from './ReservationCard';
import { orderKeys } from './shared';
import { openFile } from './TaskFile';

/** Everything about one garment: reserve it, run its markings, report them. */
export function GarmentPanel() {
  const { t } = useTranslation();
  const panel = useGarmentPanel();
  const id = panel.id ?? '';
  const itemId = panel.get('item') ?? '';
  const open = panel.isOpen && id !== '' && itemId !== '';
  const query = useQuery({
    queryKey: orderKeys.garment(id, itemId),
    queryFn: ({ signal }) => getGarment(id, itemId, signal),
    enabled: open,
  });
  const garment = query.data;
  return (
    <AppSlideout
      isOpen={open}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={garment?.recipient ?? t('orders.garments.title')}
      description={
        garment &&
        `${[garment.article, garment.color].filter(Boolean).join(' ')}, ${garment.project_name}`
      }
      footer={garment && <Reservation garment={garment} />}
    >
      <QueryState query={query} lines={8}>
        {(g) => <Content key={g.id} garment={g} />}
      </QueryState>
    </AppSlideout>
  );
}

function Content({ garment }: { garment: Garment }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const show = useMutation({ mutationFn: openFile });
  const running = garment.project_status === 'in_progress';
  const holding = garment.reserved_by === me.id;
  const files = [
    { id: garment.sheet_file_id, label: t('orders.files.sheet') },
    ...garment.mockup_file_ids.map((fid, i) => ({
      id: fid,
      label: t('orders.files.mockup', { number: i + 1 }),
    })),
  ];
  const finished = garment.status === 'finished' || garment.status === 'given';

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center gap-3">
        <SizeTag size={garment.size} />
        {files.map(
          (f) =>
            f.id && (
              <Button
                key={f.id}
                color="secondary"
                size="sm"
                onPress={() => show.mutate(f.id as string)}
              >
                {f.label}
              </Button>
            ),
        )}
      </div>
      {show.isError && <ProblemAlert error={show.error} />}
      {finished && (
        <p role="status" className="font-semibold text-md text-success-primary">
          {t('orders.garments.finished')}
        </p>
      )}
      {!running && <p className="text-sm text-tertiary">{t('orders.garments.notRunning')}</p>}
      {running && !holding && !finished && can(Permissions.ordersProduce) && (
        <p className="text-sm text-tertiary">{t('orders.garments.reserveFirst')}</p>
      )}
      <section className="flex flex-col gap-3" aria-label={t('orders.garments.markings')}>
        {garment.markings.map((m) => (
          <MarkingCard key={m.id} garment={garment} marking={m} holding={running && holding} />
        ))}
      </section>
      {garment.history && garment.history.length > 0 && (
        <section className="flex flex-col gap-2">
          <h3 className="font-semibold text-md text-primary">{t('orders.garments.history')}</h3>
          <EventList
            events={garment.history}
            label={(e) => garment.markings.find((m) => m.id === e.task_id)?.operation.label}
          />
        </section>
      )}
    </div>
  );
}

/** The footer: reserve the garment, or give it back. */
function Reservation({ garment }: { garment: Garment }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const client = useQueryClient();
  const panel = useGarmentPanel();
  const held = useReservation().data?.garment;
  // Managers may release the garment of somebody else.
  const [error, setError] = useState<unknown>(null);
  const change = useMutation({
    mutationFn: (take: boolean) =>
      take
        ? reserveItem(garment.project_id, garment.id)
        : releaseItem(garment.project_id, garment.id),
    onMutate: () => setError(null),
    onSuccess: (_, take) =>
      toast.success(t(take ? 'orders.garments.reserved' : 'orders.garments.released')),
    onError: setError,
    // Also after an error: someone else may have taken it meanwhile.
    onSettled: () => client.invalidateQueries({ queryKey: orderKeys.all }),
  });
  if (!can(Permissions.ordersProduce)) return null;
  const mine = garment.reserved_by === me.id;
  const taken = garment.reserved_by && !mine;
  const open = garment.status !== 'finished' && garment.status !== 'given';
  if (!garment.reserved_by && (!open || garment.project_status !== 'in_progress')) return null;
  const busy = !garment.reserved_by && held && held.id !== garment.id;

  return (
    <div className="flex w-full flex-col gap-2">
      {error ? <ProblemAlert error={error} /> : null}
      {taken && (
        <p className="text-sm text-tertiary">
          {t('orders.garments.takenBy')} <EventUser id={garment.reserved_by as string} />
        </p>
      )}
      {busy ? (
        <>
          <p className="text-sm text-tertiary">{t('orders.garments.busy')}</p>
          <Button
            size="lg"
            color="secondary"
            onPress={() => panel.open({ id: held.project_id, item: held.id }, { replace: true })}
          >
            {t('orders.garments.seeCurrent')}
          </Button>
        </>
      ) : (
        <Button
          size="lg"
          color={garment.reserved_by ? 'secondary' : 'primary'}
          isLoading={change.isPending}
          onPress={() => change.mutate(!garment.reserved_by)}
        >
          {t(garment.reserved_by ? 'orders.garments.release' : 'orders.garments.reserve')}
        </Button>
      )}
    </div>
  );
}
