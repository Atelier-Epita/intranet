import { createFileRoute, redirect } from '@tanstack/react-router';
import { searchText } from '../../../lib/searchText';

/** Legacy event page: redirects to the event modal of the planning. */
export const Route = createFileRoute('/app/events/$eventId')({
  beforeLoad: ({ params, search }) => {
    const at = (search as { at?: unknown }).at;
    throw redirect({
      to: '/app/events',
      search: { modal: 'event', id: params.eventId, at: searchText(at) },
      replace: true,
    });
  },
});
