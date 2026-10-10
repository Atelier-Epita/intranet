import { useEffect, useState } from 'react';
import { listPublicEvents } from '../../../api/public';
import type { PublicEvent } from '../../../api/types';
import { addDays, startOfDayIso } from '../../../lib/dates';
import type { IsoRange } from './sxEvents';

export interface PublicCalendarSeed {
  days: string[];
  events: PublicEvent[];
  nextCursor?: string;
  error: boolean;
}

/** Loads a visible public window, following cursors and cancelling obsolete navigation. */
export function usePublicCalendar(seed: PublicCalendarSeed) {
  const [range, setRange] = useState<IsoRange | null>(null);
  const [retry, setRetry] = useState(0);
  const [state, setState] = useState({ events: seed.events, error: seed.error, loading: false });
  const from = range?.from;
  const to = range?.to;
  const { days, events, nextCursor, error } = seed;
  const first = days[0];
  const last = days[days.length - 1];

  useEffect(() => {
    if (!from || !to || !first || !last) return;
    const window = { from, to };
    const controller = new AbortController();
    const seeded =
      Date.parse(from) === Date.parse(startOfDayIso(first)) &&
      Date.parse(to) === Date.parse(startOfDayIso(addDays(last, 1))) &&
      !error &&
      retry === 0;
    const initial = seeded ? events : [];
    setState({ events: initial, error: false, loading: !seeded || Boolean(nextCursor) });
    if (seeded && !nextCursor) return () => controller.abort();

    async function load() {
      try {
        let cursor = seeded ? nextCursor : undefined;
        let items = initial;
        do {
          const page = await listPublicEvents({ ...window, limit: 200, cursor }, controller.signal);
          if (controller.signal.aborted) return;
          items = [...items, ...page.items];
          cursor = page.next_cursor;
        } while (cursor);
        setState({ events: items, error: false, loading: false });
      } catch {
        if (!controller.signal.aborted) setState({ events: [], error: true, loading: false });
      }
    }
    void load();
    return () => controller.abort();
  }, [from, to, first, last, events, nextCursor, error, retry]);

  return { ...state, setRange, retry: () => setRetry((n) => n + 1) };
}
