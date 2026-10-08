import { useTranslation } from 'react-i18next';
import { AppModal } from '../../../components/overlay/AppModal';
import { useRouteOverlay } from '../../../components/overlay/useRouteOverlay';
import { CalendarTokenSection } from '../CalendarTokenSection';
import { EventDetailsModal } from '../EventDetailsModal';
import { EventEditor } from '../EventEditor';

/** Modal names of the planning (`?modal=<name>`). */
export const EVENT_MODALS = ['event', 'event-new', 'event-edit', 'calendar-feed'] as const;
export type EventModalName = (typeof EVENT_MODALS)[number];

/**
 * Event modals of the planning, driven by the URL: `?modal=event&id=…&at=…` (details),
 * `?modal=event-new&start=…&end=…` (creation prefilled with the clicked slot),
 * `?modal=event-edit&id=…` (edition) and `?modal=calendar-feed` (personal ICS feed).
 */
export function EventModals({ canCreate }: { canCreate: boolean }) {
  const { t } = useTranslation();
  const details = useRouteOverlay('event', { keys: ['at'] });
  const create = useRouteOverlay('event-new', { keys: ['start', 'end'] });
  const edit = useRouteOverlay('event-edit');
  const feed = useRouteOverlay('calendar-feed');
  const showDetails = (id: string) =>
    details.open({ id, at: undefined, start: undefined, end: undefined }, { replace: true });

  const start = create.get('start') ?? '';
  return (
    <>
      {details.isOpen && details.id && (
        <EventDetailsModal
          key={details.id}
          eventId={details.id}
          at={details.get('at')}
          onClose={details.close}
          onEdit={() => edit.open({ id: details.id, at: undefined })}
        />
      )}
      {canCreate && create.isOpen && (
        <EventEditor
          initial={{ start, end: create.get('end') ?? start, all_day: start.length === 10 }}
          onClose={create.close}
          onSaved={(saved) => showDetails(saved.id)}
        />
      )}
      {edit.isOpen && edit.id && (
        <EventEditor key={edit.id} eventId={edit.id} onClose={edit.close} onSaved={edit.close} />
      )}
      <AppModal
        isOpen={feed.isOpen}
        onOpenChange={feed.onOpenChange}
        title={t('calendarToken.title')}
        size="md"
      >
        <CalendarTokenSection withHeading={false} />
      </AppModal>
    </>
  );
}
