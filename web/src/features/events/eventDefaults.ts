import 'temporal-polyfill/global';
import type { EventValues } from './eventForm';

/** A one-hour event, or one inclusive calendar day, in the form's time zone. */
export function suggestedEnd(start: string, allDay: boolean, timezone: string): string {
  if (!start) return '';
  try {
    if (allDay) return Temporal.PlainDate.from(start).toString();
    return Temporal.PlainDateTime.from(start)
      .add({ hours: 1 })
      .toZonedDateTime(timezone)
      .toPlainDateTime()
      .toString({ smallestUnit: 'minute' });
  } catch {
    return '';
  }
}

/** Follows a changed start while preserving a valid custom end time. */
export function withStart(v: EventValues, start: string): EventValues {
  const auto = !v.end || v.end === suggestedEnd(v.start, v.all_day, v.timezone);
  const invalid = v.all_day ? v.end < start : v.end <= start;
  const end = auto || invalid ? suggestedEnd(start, v.all_day, v.timezone) : v.end;
  return { ...v, start, end };
}
