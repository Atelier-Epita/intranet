import { createFileRoute } from '@tanstack/react-router';
import { listPublicEvents } from '../../api/public';
import { addDays, isoDay, startOfDayIso } from '../../lib/dates';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { NO_STORE } from '../../lib/pageCache';
import { HomePage } from '../../pages/HomePage';

/** How far ahead the main page looks for the next event, in days (today included). */
const PLANNING_DAYS = 5;

export const Route = createFileRoute('/_public/')({
  head: pageHead('home'),
  staleTime: 60_000,
  loader: async ({ abortController }) => {
    const today = isoDay(new Date());
    try {
      const page = await listPublicEvents(
        { from: startOfDayIso(today), to: startOfDayIso(addDays(today, PLANNING_DAYS)), limit: 50 },
        loaderSignal(abortController),
      );
      return { now: new Date().toISOString(), events: page.items, error: false };
    } catch {
      return { now: new Date().toISOString(), events: [], error: true };
    }
  },
  headers: ({ loaderData }) => (loaderData?.error ? NO_STORE : undefined),
  component: Home,
});

function Home() {
  const { now, events } = Route.useLoaderData();
  return <HomePage now={now} events={events} />;
}
