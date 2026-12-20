import { createFileRoute, notFound } from '@tanstack/react-router';
import { ApiError } from '../../api/client';
import { getPublicEvent } from '../../api/public';
import type { PublicSettings } from '../../api/types';
import { eventHead } from '../../features/site/publicEvent';
import { loaderSignal } from '../../lib/loaderSignal';
import { EventPage } from '../../pages/EventPage';

/** Public event page `/events/<id>` (server-rendered, link previews); 404 unless public. */
export const Route = createFileRoute('/_public/events_/$eventId')({
  staleTime: 60_000,
  loader: async ({ params, abortController }) => {
    try {
      return { event: await getPublicEvent(params.eventId, loaderSignal(abortController)) };
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) throw notFound();
      throw err;
    }
  },
  head: ({ loaderData, match, matches }) => {
    if (!loaderData) return {};
    const all = matches as ReadonlyArray<{ routeId: string; loaderData?: unknown }>;
    const parent = all.find((m) => m.routeId === '/_public')?.loaderData as
      | { settings: PublicSettings | null }
      | undefined;
    return {
      meta: eventHead(
        loaderData.event,
        parent?.settings ?? null,
        match.pathname,
        match.context.i18n,
      ),
    };
  },
  component: Event,
});

function Event() {
  const { event } = Route.useLoaderData();
  return <EventPage event={event} />;
}
