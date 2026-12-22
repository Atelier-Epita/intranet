import '@schedule-x/theme-default/dist/index.css';
import './event-calendar.css';
import type { CalendarEvent, CalendarType } from '@schedule-x/calendar';
import { ScheduleXCalendar, useCalendarApp } from '@schedule-x/react';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { usePrefsTheme } from '../../../components/PrefsProvider';
import type { Lang } from '../../../lib/cookies';
import { APP_TIME_ZONE } from '../../../lib/dates';
import { ariaLocale } from '../../../lib/locale';
import { rootFontSize } from '../../../lib/rootFontSize';
import {
  type CalendarEntry,
  type IsoRange,
  plainDateOf,
  SX_CALENDARS,
  slotOf,
  toIsoRange,
  toSxEvent,
} from './sxEvents';
import { calendarViews } from './views';

/** Theme colour token (brand.css) usable by Schedule-X, which only takes CSS colour strings. */
const tok = (name: string) => `var(--color-${name})`;

const palette = (colorName: string, tone: string): CalendarType => ({
  colorName,
  lightColors: {
    main: tok(`${tone}-ink`),
    container: tok(`${tone}-wash`),
    onContainer: tok(`${tone}-ink`),
  },
  darkColors: {
    main: tok(`${tone}-ink`),
    container: tok(`${tone}-wash`),
    onContainer: tok(`${tone}-ink`),
  },
});

export type CalendarView = 'month' | 'week' | 'day' | 'list';

const SX_VIEWS: Record<CalendarView, string> = {
  month: 'month-grid',
  week: 'week',
  day: 'day',
  list: 'list',
};

export interface EventCalendarProps {
  occurrences: readonly CalendarEntry[];
  /** Visible window changed (navigation, view switch); load the matching occurrences. */
  onRangeChange: (range: IsoRange) => void;
  /** Click on a readable event. `at` is set for occurrences of recurring events. */
  onOpenEvent: (eventId: string, at?: string) => void;
  /** Click on an empty slot (time in week / day views, day in month view); omit to disable. */
  onCreateSlot?: (slot: { start: string; end: string }) => void;
  initialView?: CalendarView;
  /** `YYYY-MM-DD` shown first (today by default). */
  initialDate?: string;
  /** A rolling five-day view for the landing page; the full calendar uses a seven-day week. */
  preview?: boolean;
}

/**
 * Events calendar (Schedule-X, MIT core only): month / week / day / list views, French or
 * English, Paris time zone, brand colours in light and dark themes. Busy ("Réservé") slots are
 * greyed and not clickable. On phones, timed views show one complete day at a time.
 */
export function EventCalendar({
  occurrences,
  onRangeChange,
  onOpenEvent,
  onCreateSlot,
  initialView = 'week',
  initialDate,
  preview = false,
}: EventCalendarProps) {
  const { t, i18n } = useTranslation();
  const theme = usePrefsTheme();
  // Schedule-X keeps the config of its first render: read the latest handlers through a ref.
  const handlers = useRef({ onRangeChange, onOpenEvent, onCreateSlot });
  handlers.current = { onRangeChange, onOpenEvent, onCreateSlot };
  const syncWeek = useRef<(date: Temporal.PlainDate) => void>(() => {});
  const selectedDate = plainDateOf(initialDate);

  const calendar = useCalendarApp({
    views: calendarViews(preview, t('ui.calendar.fiveDays')),
    defaultView: SX_VIEWS[initialView],
    selectedDate,
    locale: ariaLocale(i18n.language as Lang),
    timezone: APP_TIME_ZONE,
    firstDayOfWeek: preview ? selectedDate.dayOfWeek : 1,
    isDark: theme === 'dark',
    isResponsive: true,
    weekOptions: {
      gridHeight: 45 * rootFontSize(),
      nDays: preview ? 5 : 7,
      eventOverlap: false,
      gridStep: 60,
    },
    dayBoundaries: { start: '00:00', end: '24:00' },
    calendars: {
      [SX_CALENDARS.event]: palette(SX_CALENDARS.event, 'blue'),
      [SX_CALENDARS.guests]: palette(SX_CALENDARS.guests, 'teal'),
      [SX_CALENDARS.private]: palette(SX_CALENDARS.private, 'violet'),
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
      beforeRender: ($app) => {
        if (preview)
          syncWeek.current = (date) => {
            $app.config.firstDayOfWeek.value = date.dayOfWeek;
          };
      },
      onSelectedDateUpdate: (date) => syncWeek.current(date),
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
      <div className="calendar-key">
        <p>{t('ui.calendar.fullDay')}</p>
        <ul aria-label={t('ui.calendar.legend')}>
          <li data-tone="blue">{t('ui.calendar.public')}</li>
          <li data-tone="teal">{t('events.externalGuests')}</li>
          {occurrences.some((o) => o.visibility === 'private' && !o.busy) && (
            <li data-tone="violet">{t('eventsApp.private')}</li>
          )}
          <li data-tone="neutral">{t('ui.calendar.busy')}</li>
        </ul>
      </div>
      <ScheduleXCalendar calendarApp={calendar} />
    </section>
  );
}
