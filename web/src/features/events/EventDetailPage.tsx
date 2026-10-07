import { useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteEvent, updateEvent } from '../../api/events';
import type { CalEvent } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatDate, formatDateTime } from '../../lib/dates';
import { EventDetails } from './EventDetails';
import { eventKeys, eventRights, refetchOnConflict, useEvent } from './queries';

export interface EventDetailPageProps {
  eventId: string;
  /** Start of the selected occurrence of a recurring event (RFC 3339). */
  at?: string;
}

/** Event detail with edit and delete (series or single occurrence) actions. */
export function EventDetailPage({ eventId, at }: EventDetailPageProps) {
  const { t } = useTranslation();
  const query = useEvent(eventId);
  return (
    <section aria-labelledby="event-title">
      <p>
        <Link to="/app/evenements">{t('eventsApp.backToPlanning')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(event) => <EventView event={event} at={at} />}
      </QueryState>
    </section>
  );
}

function EventView({ event, at }: { event: CalEvent; at?: string }) {
  const { t, i18n } = useTranslation();
  const occurrence =
    at && event.recurrence?.rrule
      ? event.all_day
        ? formatDate(at, i18n.language)
        : formatDateTime(at, i18n.language, event.timezone)
      : undefined;
  return (
    <>
      <div className="page-header">
        <div>
          <h1 id="event-title">{event.busy ? t('events.busy') : event.title}</h1>
          <p className="muted">
            {t(`eventsApp.visibility.${event.visibility}`)}
            {occurrence && <> · {t('eventsApp.occurrenceOf', { date: occurrence })}</>}
          </p>
        </div>
        <EventActions event={event} at={occurrence ? at : undefined} />
      </div>
      {event.busy && (
        <p className="warning" role="note">
          {t('eventsApp.busyNotice')}
        </p>
      )}
      <EventDetails event={event} />
    </>
  );
}

function EventActions({ event, at }: { event: CalEvent; at?: string }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const [adminMode] = useAdminMode();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [error, setError] = useState<unknown>(null);
  const rights = eventRights(event, me, can, adminMode);
  if (!rights.edit && !rights.remove) return null;

  async function run(action: () => Promise<unknown>, leave: boolean) {
    setError(null);
    try {
      const saved = await action();
      void client.invalidateQueries({ queryKey: eventKeys.occurrences() });
      if (leave) {
        client.removeQueries({ queryKey: eventKeys.detail(event.id) });
        await navigate({ to: '/app/evenements' });
      } else {
        client.setQueryData(eventKeys.detail(event.id), saved as CalEvent);
        await navigate({ to: '/app/evenements/$eventId', params: { eventId: event.id } });
      }
    } catch (err) {
      setError(err);
      refetchOnConflict(client, event.id, err);
      throw err;
    }
  }

  const skipOccurrence = () =>
    updateEvent(event.id, event.version, {
      recurrence: {
        rrule: event.recurrence?.rrule ?? '',
        exdates: [...(event.recurrence?.exdates ?? []), at ?? ''],
      },
    });

  return (
    <div className="actions">
      {rights.edit && (
        <Link
          to="/app/evenements/$eventId/modifier"
          params={{ eventId: event.id }}
          className="button"
        >
          {t('common.edit')}
        </Link>
      )}
      {rights.edit && at && (
        <ConfirmAction
          label={t('eventsApp.deleteOccurrence')}
          message={t('eventsApp.deleteOccurrenceConfirm')}
          onConfirm={() => run(skipOccurrence, false)}
        />
      )}
      {rights.remove && (
        <ConfirmAction
          danger
          label={event.recurrence?.rrule ? t('eventsApp.deleteSeries') : t('common.delete')}
          message={t('eventsApp.deleteConfirm', { title: event.title })}
          onConfirm={() => run(() => deleteEvent(event.id, event.version), true)}
        />
      )}
      {error ? <ProblemAlert error={error} /> : null}
    </div>
  );
}
