import 'temporal-polyfill/global';
import { useState } from 'react';
import { vi } from 'vitest';

/** Last config passed to `useCalendarApp` and events set on the fake app. */
export const sxMock = {
  config: undefined as undefined | Record<string, unknown>,
  events: [] as Array<Record<string, unknown>>,
  theme: 'light',
};

/** Visible week reported by the fake calendar on render. */
export const SX_RANGE = {
  start: Temporal.ZonedDateTime.from('2026-10-05T00:00:00+02:00[Europe/Paris]'),
  end: Temporal.ZonedDateTime.from('2026-10-12T00:00:00+02:00[Europe/Paris]'),
};

type Callbacks = {
  onRender?: (app: unknown) => void;
  onRangeUpdate?: (range: typeof SX_RANGE) => void;
  onEventClick?: (event: Record<string, unknown>) => void;
  onClickDateTime?: (dateTime: Temporal.ZonedDateTime) => void;
  onClickDate?: (date: Temporal.PlainDate) => void;
};

/**
 * Stand-in for `@schedule-x/react` (Schedule-X needs layout APIs jsdom lacks): renders the
 * events as buttons and exposes buttons triggering the configured callbacks.
 */
export function mockScheduleXModule() {
  return {
    useCalendarApp: (config: Record<string, unknown>) => {
      const [app] = useState(() => {
        sxMock.config = config;
        return {
          events: { set: vi.fn((list: Array<Record<string, unknown>>) => (sxMock.events = list)) },
          setTheme: vi.fn((theme: string) => (sxMock.theme = theme)),
        };
      });
      return app;
    },
    ScheduleXCalendar: () => {
      const [, refresh] = useState(0);
      const callbacks = (sxMock.config?.callbacks ?? {}) as Callbacks;
      return (
        <div data-testid="schedule-x">
          <button
            type="button"
            onClick={() => {
              callbacks.onRender?.({ calendarState: { range: { value: SX_RANGE } } });
              refresh((n) => n + 1);
            }}
          >
            sx-render
          </button>
          <button type="button" onClick={() => callbacks.onRangeUpdate?.(SX_RANGE)}>
            sx-range
          </button>
          <button
            type="button"
            onClick={() =>
              callbacks.onClickDateTime?.(
                Temporal.ZonedDateTime.from('2026-10-08T14:00:00+02:00[Europe/Paris]'),
              )
            }
          >
            sx-slot
          </button>
          <button
            type="button"
            onClick={() => callbacks.onClickDate?.(Temporal.PlainDate.from('2026-10-09'))}
          >
            sx-day
          </button>
          {sxMock.events.map((e) => (
            <button key={String(e.id)} type="button" onClick={() => callbacks.onEventClick?.(e)}>
              {String(e.title)}
            </button>
          ))}
        </div>
      );
    },
  };
}
