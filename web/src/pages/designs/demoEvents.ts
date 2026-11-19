import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../../api/types';
import { addDays, startOfDayIso } from '../../lib/dates';

export const DEMO_DAY = '2026-10-12';
const SLOTS = [
  { id: 'open', day: 0, hour: 18, site: 'kb' },
  { id: 'laser', day: 1, hour: 17, site: 'strasbourg' },
  { id: 'repair', day: 2, hour: 14, site: 'kb' },
  { id: 'print', day: 3, hour: 18, site: 'kb' },
  { id: 'textile', day: 4, hour: 12, site: 'strasbourg' },
] as const;

/** One explicit sample dataset for the early event lists and the optional full calendar. */
export function useDemoEvents(from = DEMO_DAY): PublicEvent[] {
  const { t } = useTranslation();
  return SLOTS.map((slot) => {
    const day = startOfDayIso(addDays(from, slot.day));
    return {
      id: slot.id,
      title: t(`designs.events.${slot.id}`),
      description: '',
      site_id: slot.site,
      starts_at: day.replace('T00:00:00', `T${slot.hour}:00:00`),
      ends_at: day.replace('T00:00:00', `T${slot.hour + 3}:00:00`),
      location: slot.site === 'kb' ? 'Le Kremlin-Bicêtre' : 'Strasbourg',
      all_day: false,
      external_guests_allowed: true,
    };
  });
}
