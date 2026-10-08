import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { QueryState } from '../../../app/QueryState';
import { RouteModal } from '../../../components/overlay/RouteModal';
import { EventDetails } from '../EventDetails';
import { EventForm } from '../EventFormPage';
import { EMPTY_EVENT } from '../eventForm';
import { useEvent } from '../queries';

function EventPreview({ id, at }: { id: string; at?: string }) {
  const { t } = useTranslation();
  const query = useEvent(id);
  return (
    <QueryState query={query} lines={6}>
      {(event) => (
        <div className="legacy-flow">
          {event.busy ? <p>{t('eventsApp.busyNotice')}</p> : <EventDetails event={event} />}
          <Link
            to="/app/events/$eventId"
            params={{ eventId: id }}
            search={at ? { at } : {}}
            className="font-semibold"
          >
            {t('ui.calendar.openEvent')}
          </Link>
        </div>
      )}
    </QueryState>
  );
}

/**
 * Event modals of the planning, driven by the URL: `?modal=event&id=…&at=…` (details) and
 * `?modal=event-new&start=…&end=…` (creation prefilled with the clicked slot). The events module
 * replaces the legacy form / details inside with the final modal content.
 */
export function EventModals({ canCreate }: { canCreate: boolean }) {
  const { t } = useTranslation();
  return (
    <>
      <RouteModal name="event" title={t('ui.calendar.eventTitle')} size="lg" keys={['at']}>
        {({ id, get }) => (id ? <EventPreview id={id} at={get('at')} /> : null)}
      </RouteModal>
      {canCreate && (
        <RouteModal
          name="event-new"
          title={t('eventsApp.createTitle')}
          size="lg"
          keys={['start', 'end']}
          isDismissable={false}
          bodyClassName="legacy-flow"
        >
          {({ get }) => {
            const start = get('start') ?? '';
            const end = get('end') ?? start;
            return (
              <EventForm initial={{ ...EMPTY_EVENT, start, end, all_day: start.length === 10 }} />
            );
          }}
        </RouteModal>
      )}
    </>
  );
}
