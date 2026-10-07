import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { EventCreatePage } from '../../../features/events/EventFormPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/evenements/nouveau')({
  beforeLoad: guard(Permissions.eventsCreate),
  component: () => <EventCreatePage />,
});
