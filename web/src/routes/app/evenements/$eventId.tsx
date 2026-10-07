import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { EventDetailPage } from '../../../features/events/EventDetailPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/evenements/$eventId')({
  beforeLoad: guard(Permissions.eventsRead),
  validateSearch: (search: Record<string, unknown>): { at?: string } => ({
    at:
      typeof search.at === 'string' && !Number.isNaN(Date.parse(search.at)) ? search.at : undefined,
  }),
  component: EventRoute,
});

function EventRoute() {
  const { eventId } = Route.useParams();
  const { at } = Route.useSearch();
  return <EventDetailPage key={eventId} eventId={eventId} at={at} />;
}
