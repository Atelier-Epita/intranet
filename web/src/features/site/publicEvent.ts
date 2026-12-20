import type { i18n } from 'i18next';
import type { PublicEventDetail, PublicSettings } from '../../api/types';
import { APP_TIME_ZONE, formatTime, isoDay } from '../../lib/dates';
import { type MetaTag, plainText, socialMeta } from '../../lib/head';

/** Event ID of a public occurrence ID (`<event>:<start>` for recurring events). */
export function eventIdOf(occurrenceId: string): string {
  return occurrenceId.split(':')[0] ?? occurrenceId;
}

function longDay(iso: string, locale: string): string {
  return new Intl.DateTimeFormat(locale, {
    timeZone: APP_TIME_ZONE,
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(new Date(iso));
}

/** Human date of a slot: "samedi 9 janvier 2027, 14:00 – 18:00", spanning days when needed. */
export function formatSlot(
  slot: { starts_at: string; ends_at: string },
  allDay: boolean,
  locale: string,
): string {
  // The end is exclusive: an all-day event ending at midnight ends the day before.
  const lastMs = Math.max(Date.parse(slot.starts_at), Date.parse(slot.ends_at) - 1);
  const last = new Date(lastMs).toISOString();
  const sameDay = isoDay(new Date(slot.starts_at)) === isoDay(new Date(lastMs));
  if (allDay) {
    return sameDay
      ? longDay(slot.starts_at, locale)
      : `${longDay(slot.starts_at, locale)} – ${longDay(last, locale)}`;
  }
  const start = `${longDay(slot.starts_at, locale)}, ${formatTime(slot.starts_at, locale)}`;
  return sameDay
    ? `${start} – ${formatTime(slot.ends_at, locale)}`
    : `${start} – ${longDay(slot.ends_at, locale)}, ${formatTime(slot.ends_at, locale)}`;
}

/** Site name and free-text location of an event. */
export function placeOf(event: PublicEventDetail, settings: PublicSettings | null): string {
  const site = settings?.sites.find((s) => s.id === event.site_id)?.name;
  return [site, event.location].filter(Boolean).join(' · ');
}

/** Head of the public event page: only fields of the public API response. */
export function eventHead(
  event: PublicEventDetail,
  settings: PublicSettings | null,
  path: string,
  i18n: i18n,
): MetaTag[] {
  const { t, language } = i18n;
  const when = event.next ? formatSlot(event.next, event.all_day, language) : t('events.endedLead');
  const facts = [when, placeOf(event, settings)].filter(Boolean).join(' · ');
  const text = plainText(event.description);
  const title = t('events.pageTitle', { title: event.title });
  return [
    { title },
    ...socialMeta({
      title: event.title,
      description: text ? `${facts} — ${text}` : facts,
      path,
      lang: language,
    }),
  ];
}
