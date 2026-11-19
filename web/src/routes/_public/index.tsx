import { createFileRoute } from '@tanstack/react-router';
import { listPublicEvents } from '../../api/public';
import { addDays, dayRange, isoDay, startOfDayIso } from '../../lib/dates';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { HomePage } from '../../pages/HomePage';

/** Number of days shown on the main page planning (today included). */
const PLANNING_DAYS = 7;

export const Route = createFileRoute('/_public/')({
  head: pageHead('home', true),
  staleTime: 60_000,
  loader: async ({ abortController }) => {
    const today = isoDay(new Date());
    const days = dayRange(today, PLANNING_DAYS);
    try {
      const page = await listPublicEvents(
        { from: startOfDayIso(today), to: startOfDayIso(addDays(today, PLANNING_DAYS)), limit: 50 },
        loaderSignal(abortController),
      );
      return { today, days, events: page.items, nextCursor: page.next_cursor, error: false };
    } catch {
      return { today, days, events: [], error: true };
    }
  },
  component: Home,
});

function Home() {
  return <HomePage {...Route.useLoaderData()} />;
}
