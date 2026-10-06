import { createFileRoute } from '@tanstack/react-router';
import { listPublicEvents } from '../../api/public';
import type { CursorState } from '../../lib/cursorTrail';
import { addDays, dayRange, isIsoDay, isoDay, startOfDayIso } from '../../lib/dates';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { EventsPage } from '../../pages/EventsPage';

const EVENTS_PERIOD_DAYS = 7;
const PAGE_SIZE = 30;

interface EventsSearch extends CursorState {
  from?: string;
}

export const Route = createFileRoute('/_public/evenements')({
  head: pageHead('events'),
  staleTime: 60_000,
  validateSearch: (search: Record<string, unknown>): EventsSearch => ({
    from: isIsoDay(search.from) ? search.from : undefined,
    cursor: typeof search.cursor === 'string' && search.cursor ? search.cursor : undefined,
    trail: typeof search.trail === 'string' ? search.trail : undefined,
  }),
  loaderDeps: ({ search }) => search,
  loader: async ({ deps, abortController }) => {
    const today = isoDay(new Date());
    const from = deps.from ?? today;
    const days = dayRange(from, EVENTS_PERIOD_DAYS);
    try {
      const page = await listPublicEvents(
        {
          from: startOfDayIso(from),
          to: startOfDayIso(addDays(from, EVENTS_PERIOD_DAYS)),
          limit: PAGE_SIZE,
          cursor: deps.cursor,
        },
        loaderSignal(abortController),
      );
      return { today, from, days, events: page.items, nextCursor: page.next_cursor, error: false };
    } catch {
      return { today, from, days, events: [], nextCursor: undefined, error: true };
    }
  },
  component: Events,
});

function Events() {
  const data = Route.useLoaderData();
  const search = Route.useSearch();
  const navigate = Route.useNavigate();
  return (
    <EventsPage
      {...data}
      cursor={{ cursor: search.cursor, trail: search.trail }}
      onPeriod={(from) => navigate({ search: { from } })}
      onCursor={(state) => navigate({ search: { from: search.from, ...state } })}
    />
  );
}
