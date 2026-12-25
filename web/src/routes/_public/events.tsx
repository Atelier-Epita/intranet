import { createFileRoute } from '@tanstack/react-router';
import { listPublicEvents } from '../../api/public';
import { addDays, dayRange, isIsoDay, isoDay, startOfDayIso } from '../../lib/dates';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { NO_STORE } from '../../lib/pageCache';
import { EventsPage } from '../../pages/EventsPage';

const EVENTS_PERIOD_DAYS = 7;
const PAGE_SIZE = 30;

interface EventsSearch {
  from?: string;
}

export const Route = createFileRoute('/_public/events')({
  head: pageHead('events', (t) => t('events.lead')),
  staleTime: 60_000,
  validateSearch: (search: Record<string, unknown>): EventsSearch => ({
    from: isIsoDay(search.from) ? search.from : undefined,
  }),
  loaderDeps: ({ search }) => search,
  loader: async ({ deps, abortController }) => {
    const today = isoDay(new Date());
    const from = deps.from ?? today;
    // Only the current period can announce what is on now.
    const now = from === today ? new Date().toISOString() : undefined;
    const days = dayRange(from, EVENTS_PERIOD_DAYS);
    try {
      const page = await listPublicEvents(
        {
          from: startOfDayIso(from),
          to: startOfDayIso(addDays(from, EVENTS_PERIOD_DAYS)),
          limit: PAGE_SIZE,
        },
        loaderSignal(abortController),
      );
      return {
        today,
        now,
        from,
        days,
        events: page.items,
        nextCursor: page.next_cursor,
        error: false,
      };
    } catch {
      return { today, now, from, days, events: [], nextCursor: undefined, error: true };
    }
  },
  headers: ({ loaderData }) => (loaderData?.error ? NO_STORE : undefined),
  component: Events,
});

function Events() {
  const data = Route.useLoaderData();
  return <EventsPage key={data.from} {...data} />;
}
