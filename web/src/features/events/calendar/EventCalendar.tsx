import '@schedule-x/theme-default/dist/index.css';
import './event-calendar.css';
import {
  type CalendarEvent,
  createViewDay,
  createViewList,
  createViewMonthAgenda,
  createViewMonthGrid,
  createViewWeek,
} from '@schedule-x/calendar';
import { ScheduleXCalendar, useCalendarApp } from '@schedule-x/react';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import type { Occurrence } from '../../../api/eventTypes';
import { usePrefsTheme } from '../../../components/PrefsProvider';
import type { Lang } from '../../../lib/cookies';
import { APP_TIME_ZONE } from '../../../lib/dates';
import { ariaLocale } from '../../../lib/locale';
import {
  type IsoRange,
  plainDateOf,
  SX_CALENDARS,
  slotOf,
  toIsoRange,
  toSxEvent,
} from './sxEvents';

/** Theme colour token (brand.css) usable by Schedule-X, which only takes CSS colour strings. */
const tok = (name: string) => `var(--color-${name})`;

export type CalendarView = 'month' | 'week' | 'day' | 'list';

const SX_VIEWS: Record<CalendarView, string> = {
  month: 'month-grid',
  week: 'week',
  day: 'day',
  list: 'list',
};

export interface EventCalendarProps {
  occurrences: readonly Occurrence[];
  /** Visible window changed (navigation, view switch); load the matching occurrences. */
  onRangeChange: (range: IsoRange) => void;
  /** Click on a readable event. `at` is set for occurrences of recurring events. */
  onOpenEvent: (eventId: string, at?: string) => void;
  /** Click on an empty slot (time in week / day views, day in month view); omit to disable. */
  onCreateSlot?: (slot: { start: string; end: string }) => void;
  initialView?: CalendarView;
  /** `YYYY-MM-DD` shown first (today by default). */
  initialDate?: string;
}

/**
 * Events calendar (Schedule-X, MIT core only): month / week / day / list views, French or
 * English, Paris time zone, brand colours in light and dark themes. Busy ("Réservé") slots are
 * greyed and not clickable. On small screens Schedule-X switches to its agenda layouts.
 */
export function EventCalendar({
  occurrences,
  onRangeChange,
  onOpenEvent,
  onCreateSlot,
  initialView = 'week',
  initialDate,
}: EventCalendarProps) {
  const { t, i18n } = useTranslation();
  const theme = usePrefsTheme();
  // Schedule-X keeps the config of its first render: read the latest handlers through a ref.
  const handlers = useRef({ onRangeChange, onOpenEvent, onCreateSlot });
  handlers.current = { onRangeChange, onOpenEvent, onCreateSlot };

  const calendar = useCalendarApp({
    views: [
      createViewMonthGrid(),
      createViewWeek(),
      createViewDay(),
      createViewList(),
      createViewMonthAgenda(),
    ],
    defaultView: SX_VIEWS[initialView],
    selectedDate: plainDateOf(initialDate),
    locale: ariaLocale(i18n.language as Lang),
    timezone: APP_TIME_ZONE,
    firstDayOfWeek: 1,
    isDark: theme === 'dark',
    isResponsive: true,
    weekOptions: { gridHeight: 1600, eventOverlap: true },
    dayBoundaries: { start: '06:00', end: '24:00' },
    calendars: {
      [SX_CALENDARS.event]: {
        colorName: SX_CALENDARS.event,
        lightColors: {
          main: tok('brand-500'),
          container: tok('brand-100'),
          onContainer: tok('brand-950'),
        },
        darkColors: {
          main: tok('brand-500'),
          container: tok('brand-950'),
          onContainer: tok('brand-100'),
        },
      },
      [SX_CALENDARS.busy]: {
        colorName: SX_CALENDARS.busy,
        readonly: true,
        lightColors: {
          main: tok('neutral-400'),
          container: tok('neutral-100'),
          onContainer: tok('neutral-600'),
        },
        darkColors: {
          main: tok('neutral-500'),
          container: tok('neutral-800'),
          onContainer: tok('neutral-300'),
        },
      },
    },
    callbacks: {
      onRender: ($app) => {
        const range = $app.calendarState.range.value;
        if (range) handlers.current.onRangeChange(toIsoRange(range));
      },
      onRangeUpdate: (range) => handlers.current.onRangeChange(toIsoRange(range)),
      onEventClick: (event: CalendarEvent) => {
        if (event.busy) return;
        handlers.current.onOpenEvent(String(event.eventId), event.occurrenceStart);
      },
      onClickDateTime: (dateTime) => handlers.current.onCreateSlot?.(slotOf(dateTime)),
      onClickDate: (date) => handlers.current.onCreateSlot?.(slotOf(date)),
    },
  });

  useEffect(() => {
    calendar?.events.set(occurrences.map((o) => toSxEvent(o, t('ui.calendar.busy'))));
  }, [calendar, occurrences, t]);

  useEffect(() => {
    calendar?.setTheme(theme);
  }, [calendar, theme]);

  return (
    <section aria-label={t('ui.calendar.label')} className="event-calendar" data-ui>
      <ScheduleXCalendar calendarApp={calendar} />
    </section>
  );
}
