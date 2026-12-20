import { describe, expect, it } from 'vitest';
import type { PublicEventDetail, PublicSettings } from '../../api/types';
import { createI18n } from '../../i18n';
import { eventHead, eventIdOf, formatSlot, placeOf } from './publicEvent';

const event: PublicEventDetail = {
  id: 'e1',
  title: 'Atelier soudure',
  description: '**Apprenez** à souder.',
  site_id: 'kb',
  location: 'Salle 2',
  all_day: false,
  external_guests_allowed: true,
  recurring: true,
  next: { starts_at: '2027-01-09T13:00:00Z', ends_at: '2027-01-09T17:00:00Z' },
};
const settings = { sites: [{ id: 'kb', name: 'Kremlin-Bicêtre' }] } as unknown as PublicSettings;
const content = (meta: object[], key: string) =>
  (meta as Array<{ property?: string; content?: string }>).find((m) => m.property === key)?.content;

describe('public event helpers', () => {
  it('maps occurrence IDs to event IDs', () => {
    expect(eventIdOf('01J:1767960000')).toBe('01J');
    expect(eventIdOf('01J')).toBe('01J');
  });

  it('formats slots in the app time zone', () => {
    expect(formatSlot(event.next ?? { starts_at: '', ends_at: '' }, false, 'fr')).toBe(
      'samedi 9 janvier 2027, 14:00 – 18:00',
    );
    expect(
      formatSlot(
        { starts_at: '2027-01-08T23:00:00Z', ends_at: '2027-01-09T23:00:00Z' },
        true,
        'fr',
      ),
    ).toBe('samedi 9 janvier 2027');
    expect(
      formatSlot(
        { starts_at: '2027-01-08T23:00:00Z', ends_at: '2027-01-10T23:00:00Z' },
        true,
        'en',
      ),
    ).toBe('Saturday, January 9, 2027 – Sunday, January 10, 2027');
    expect(
      formatSlot(
        { starts_at: '2027-01-09T20:00:00Z', ends_at: '2027-01-10T02:00:00Z' },
        false,
        'fr',
      ),
    ).toBe('samedi 9 janvier 2027, 21:00 – dimanche 10 janvier 2027, 03:00');
  });

  it('builds the preview from public fields only', () => {
    expect(placeOf(event, settings)).toBe('Kremlin-Bicêtre · Salle 2');
    expect(placeOf(event, null)).toBe('Salle 2');
    const meta = eventHead(event, settings, '/events/e1', createI18n('fr'));
    expect(meta[0]).toEqual({ title: "Atelier soudure — L'Atelier" });
    expect(content(meta, 'og:title')).toBe('Atelier soudure');
    expect(content(meta, 'og:description')).toBe(
      'samedi 9 janvier 2027, 14:00 – 18:00 · Kremlin-Bicêtre · Salle 2 — Apprenez à souder.',
    );
    const ended = eventHead(
      { ...event, next: null, description: '' },
      null,
      '/x',
      createI18n('en'),
    );
    expect(content(ended, 'og:description')).toBe('This event is over. · Salle 2');
  });
});
