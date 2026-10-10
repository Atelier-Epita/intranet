import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteEvent, updateEvent } from '../../api/events';
import type { CalEvent } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { AppModal } from '../../components/overlay/AppModal';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { formatDate, formatDateTime } from '../../lib/dates';
import { EventDetails } from './EventDetails';
import { eventKeys, eventRights, refetchOnConflict, useEvent } from './queries';

export interface EventDetailsModalProps {
  eventId: string;
  /** Start of the selected occurrence of a recurring event (RFC 3339). */
  at?: string;
  onClose: () => void;
  onEdit: () => void;
}

/** Localised start of the selected occurrence of a recurring event, if any. */
function occurrenceLabel(event: CalEvent, at: string | undefined, locale: string) {
  if (!at || !event.recurrence?.rrule) return undefined;
  return event.all_day ? formatDate(at, locale) : formatDateTime(at, locale, event.timezone);
}

/** Event details in a modal with edit and delete (series or single occurrence) actions. */
export function EventDetailsModal({ eventId, at, onClose, onEdit }: EventDetailsModalProps) {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const [adminMode] = useAdminMode();
  const query = useEvent(eventId);
  const [error, setError] = useState<unknown>(null);
  const event = query.data;
  const rights = event ? eventRights(event, me, can, adminMode) : undefined;
  const occurrence = event ? occurrenceLabel(event, at, i18n.language) : undefined;
  const description = event && !event.busy && (
    <>
      {t(`eventsApp.visibility.${event.visibility}`)}
      {occurrence && <> · {t('eventsApp.occurrenceOf', { date: occurrence })}</>}
    </>
  );

  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={event ? (event.busy ? t('events.busy') : event.title) : t('ui.calendar.eventTitle')}
      description={description}
      size="lg"
      footer={
        event &&
        rights &&
        (rights.edit || rights.remove) && (
          <EventActions
            event={event}
            rights={rights}
            at={occurrence ? at : undefined}
            onEdit={onEdit}
            onDeleted={onClose}
            onError={setError}
          />
        )
      }
    >
      <QueryState query={query} lines={6}>
        {(e) => (
          <div className="flex flex-col gap-4">
            {error ? <ProblemAlert error={error} /> : null}
            {e.busy && (
              <p role="note" className="rounded-lg bg-secondary px-3 py-2 text-secondary text-sm">
                {t('eventsApp.busyNotice')}
              </p>
            )}
            <EventDetails event={e} />
          </div>
        )}
      </QueryState>
    </AppModal>
  );
}

interface EventActionsProps {
  event: CalEvent;
  rights: ReturnType<typeof eventRights>;
  at?: string;
  onEdit: () => void;
  onDeleted: () => void;
  onError: (err: unknown) => void;
}

function EventActions({ event, rights, at, onEdit, onDeleted, onError }: EventActionsProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const [busy, setBusy] = useState(false);

  async function run(action: () => Promise<CalEvent | undefined>, message: string) {
    onError(null);
    setBusy(true);
    try {
      const saved = await action();
      void client.invalidateQueries({ queryKey: eventKeys.occurrences() });
      toast.success(message);
      if (saved) {
        client.setQueryData(eventKeys.detail(event.id), saved);
      } else {
        client.removeQueries({ queryKey: eventKeys.detail(event.id) });
        onDeleted();
      }
    } catch (err) {
      onError(err);
      refetchOnConflict(client, event.id, err);
    } finally {
      setBusy(false);
    }
  }

  async function skipOccurrence() {
    const ok = await confirm({
      title: t('eventsApp.deleteOccurrence'),
      description: t('eventsApp.deleteOccurrenceConfirm'),
      destructive: true,
    });
    if (!ok) return;
    await run(
      () =>
        updateEvent(event.id, event.version, {
          recurrence: {
            rrule: event.recurrence?.rrule ?? '',
            exdates: [...(event.recurrence?.exdates ?? []), at ?? ''],
          },
        }),
      t('eventsApp.occurrenceDeleted'),
    );
  }

  async function remove() {
    const ok = await confirm({
      title: event.recurrence?.rrule ? t('eventsApp.deleteSeries') : t('eventsApp.deleteTitle'),
      description: t('eventsApp.deleteConfirm', { title: event.title }),
      confirmLabel: t('common.delete'),
      destructive: true,
    });
    if (!ok) return;
    await run(async () => {
      await deleteEvent(event.id, event.version);
      return undefined;
    }, t('eventsApp.deleted'));
  }

  return (
    <>
      {rights.remove && (
        <Button
          color="secondary-destructive"
          size="md"
          iconLeading={Trash01}
          isDisabled={busy}
          onPress={remove}
          className="sm:mr-auto"
        >
          {event.recurrence?.rrule ? t('eventsApp.deleteSeries') : t('common.delete')}
        </Button>
      )}
      {rights.edit && at && (
        <Button color="secondary" size="md" isDisabled={busy} onPress={skipOccurrence}>
          {t('eventsApp.deleteOccurrence')}
        </Button>
      )}
      {rights.edit && (
        <Button size="md" iconLeading={Edit01} isDisabled={busy} onPress={onEdit}>
          {t('common.edit')}
        </Button>
      )}
    </>
  );
}
