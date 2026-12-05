import { createFileRoute } from '@tanstack/react-router';
import { listPublicEvents } from '../../api/public';
import { addDays, dayRange, isoDay, startOfDayIso } from '../../lib/dates';
import { pageHead } from '../../lib/head';
import { loaderSignal } from '../../lib/loaderSignal';
import { HomePage } from '../../pages/HomePage';

/** Number of days on the main page timeline (today included). */
const PLANNING_DAYS = 5;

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
      return { now: new Date().toISOString(), days, events: page.items, error: false };
    } catch {
      return { now: new Date().toISOString(), days, events: [], error: true };
    }
  },
  component: Home,
});

function Home() {
  return <HomePage {...Route.useLoaderData()} />;
}
