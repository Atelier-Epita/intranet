import { describe, expect, it } from 'vitest';
import { createI18n } from '../../i18n';
import {
  buildRrule,
  NO_RECURRENCE,
  parseRecurrence,
  recurrenceSummary,
  untilDay,
  validateRecurrence,
  weekdayName,
} from './rrule';

const TZ = 'Europe/Paris';

describe('rrule', () => {
  it('parses simple rules', () => {
    expect(parseRecurrence(undefined, undefined, TZ)).toEqual(NO_RECURRENCE);
    expect(parseRecurrence('FREQ=WEEKLY;INTERVAL=2;BYDAY=TU,TH;COUNT=10', ['x'], TZ)).toMatchObject(
      {
        freq: 'weekly',
        interval: '2',
        byDay: ['TU', 'TH'],
        end: 'count',
        count: '10',
        exdates: ['x'],
      },
    );
    expect(parseRecurrence('RRULE:FREQ=DAILY;UNTIL=20261231T225959Z', [], TZ)).toMatchObject({
      freq: 'daily',
      interval: '1',
      end: 'until',
      until: '2026-12-31',
    });
    expect(parseRecurrence('FREQ=MONTHLY', [], TZ).end).toBe('never');
  });

  it('keeps unsupported rules as custom', () => {
    for (const rule of ['FREQ=YEARLY', 'FREQ=MONTHLY;BYDAY=1MO', 'FREQ=DAILY;BYHOUR=9']) {
      expect(parseRecurrence(rule, [], TZ)).toMatchObject({ freq: 'custom', custom: rule });
    }
  });

  it('reads UNTIL values', () => {
    expect(untilDay('20261231', TZ)).toBe('2026-12-31');
    expect(untilDay('20261231T230000Z', TZ)).toBe('2027-01-01');
    expect(untilDay('bad', TZ)).toBe('');
  });

  it('builds rules', () => {
    expect(buildRrule(NO_RECURRENCE, TZ)).toBe('');
    expect(buildRrule({ ...NO_RECURRENCE, freq: 'custom', custom: 'RRULE:FREQ=YEARLY' }, TZ)).toBe(
      'FREQ=YEARLY',
    );
    expect(
      buildRrule(
        {
          ...NO_RECURRENCE,
          freq: 'weekly',
          interval: '2',
          byDay: ['FR', 'MO'],
          end: 'count',
          count: '5',
        },
        TZ,
      ),
    ).toBe('FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR;COUNT=5');
    expect(
      buildRrule({ ...NO_RECURRENCE, freq: 'daily', end: 'until', until: '2026-12-31' }, TZ),
    ).toBe('FREQ=DAILY;UNTIL=20261231T225959Z');
  });

  it('validates', () => {
    expect(validateRecurrence(NO_RECURRENCE, '2026-10-01')).toEqual({});
    expect(validateRecurrence({ ...NO_RECURRENCE, freq: 'custom', custom: 'x' }, '')).toEqual({
      custom: 'invalid',
    });
    expect(
      validateRecurrence(
        { ...NO_RECURRENCE, freq: 'daily', interval: '0', end: 'until', until: '2026-01-01' },
        '2026-10-01',
      ),
    ).toEqual({ interval: 'invalid', until: 'invalid' });
    expect(
      validateRecurrence({ ...NO_RECURRENCE, freq: 'daily', end: 'count', count: '0' }, ''),
    ).toEqual({ count: 'invalid' });
  });

  it('summarises in French and English', () => {
    const fr = createI18n('fr');
    const en = createI18n('en');
    const weekly = parseRecurrence('FREQ=WEEKLY;INTERVAL=2;BYDAY=TU,TH;COUNT=10', [], TZ);
    expect(recurrenceSummary(weekly, fr.t, 'fr')).toBe(
      'Toutes les 2 semaines le mardi et jeudi, 10 fois',
    );
    expect(recurrenceSummary(weekly, en.t, 'en')).toBe(
      'Every 2 weeks on Tuesday and Thursday, 10 times',
    );
    const daily = parseRecurrence('FREQ=DAILY;UNTIL=20261231', [], TZ);
    expect(recurrenceSummary(daily, fr.t, 'fr')).toBe("Tous les jours, jusqu'au 31 déc. 2026");
    expect(recurrenceSummary(NO_RECURRENCE, en.t, 'en')).toBe('Does not repeat');
    expect(
      recurrenceSummary({ ...NO_RECURRENCE, freq: 'custom', custom: 'FREQ=YEARLY' }, en.t, 'en'),
    ).toBe('Custom rule: FREQ=YEARLY');
    expect(weekdayName('MO', 'en', 'short')).toBe('Mon');
  });
});
