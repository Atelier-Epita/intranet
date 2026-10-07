import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { EventEditPage } from '../../../features/events/EventFormPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/evenements/$eventId_/modifier')({
  beforeLoad: guard(Permissions.eventsRead),
  component: EventEditRoute,
});

function EventEditRoute() {
  const { eventId } = Route.useParams();
  return <EventEditPage eventId={eventId} />;
}
