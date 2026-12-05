import { createFileRoute } from '@tanstack/react-router';
import { listPublicEvents } from '../../api/public';
import { addDays, isoDay, startOfDayIso } from '../../lib/dates';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { HomePage } from '../../pages/HomePage';

/** How far ahead the main page looks for the next event, in days (today included). */
const PLANNING_DAYS = 5;

export const Route = createFileRoute('/_public/')({
  head: pageHead('home', true),
  staleTime: 60_000,
  loader: async ({ abortController }) => {
    const today = isoDay(new Date());
    try {
      const page = await listPublicEvents(
        { from: startOfDayIso(today), to: startOfDayIso(addDays(today, PLANNING_DAYS)), limit: 50 },
        loaderSignal(abortController),
      );
      return { now: new Date().toISOString(), events: page.items };
    } catch {
      return { now: new Date().toISOString(), events: [] };
    }
  },
  component: Home,
});

function Home() {
  return <HomePage {...Route.useLoaderData()} />;
}
