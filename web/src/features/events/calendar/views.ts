import {
  createViewDay,
  createViewList,
  createViewMonthAgenda,
  createViewMonthGrid,
  createViewWeek,
} from '@schedule-x/calendar';
import { APP_TIME_ZONE } from '../../../lib/dates';

/** Schedule-X's 23:59 range otherwise clips events ending in the final minute of a day. */
function fullDays(view: ReturnType<typeof createViewWeek>) {
  const setRange = view.setDateRange;
  view.setDateRange = (config) => {
    const range = setRange(config);
    if (range.end.hour === 23 && range.end.minute === 59) {
      return {
        ...range,
        end: range.end.add({ days: 1 }).startOfDay().subtract({ nanoseconds: 1 }),
      };
    }
    return range;
  };
  return view;
}

/** Compact preview navigation advances five days without skipping the weekend. */
export function calendarViews(preview: boolean, fiveDaysLabel: string) {
  const week = createViewWeek();
  if (preview) {
    week.label = fiveDaysLabel;
    week.backwardForwardUnits = 5;
    week.setDateRange = ({ date }) => {
      const start = date.toZonedDateTime(APP_TIME_ZONE).startOfDay();
      return { start, end: start.add({ days: 5 }).subtract({ nanoseconds: 1 }) };
    };
    return [week, fullDays(createViewDay()), fullDays(createViewList())] as [
      typeof week,
      ...(typeof week)[],
    ];
  }
  return [
    fullDays(createViewMonthGrid()),
    fullDays(week),
    fullDays(createViewDay()),
    fullDays(createViewList()),
    fullDays(createViewMonthAgenda()),
  ] as [typeof week, ...(typeof week)[]];
}
