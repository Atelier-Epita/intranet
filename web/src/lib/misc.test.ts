import { afterEach, describe, expect, it, vi } from 'vitest';
import { parsePrefs, readDocumentCookie, writePrefCookie } from './cookies';
import { hasPreviousPage, nextPage, previousPage } from './cursorTrail';
import { addDays, dayRange, formatDay, formatTime, isIsoDay, isoDay, startOfDayIso } from './dates';
import { LOADER_TIMEOUT_MS, loaderSignal } from './loaderSignal';
import { safeRedirect } from './redirect';

describe('dates', () => {
  it('computes days in Europe/Paris', () => {
    expect(isoDay(new Date('2026-10-05T22:30:00Z'))).toBe('2026-10-06');
    expect(addDays('2026-10-30', 3)).toBe('2026-11-02');
    expect(addDays('2026-10-01', -1)).toBe('2026-09-30');
    expect(dayRange('2026-12-30', 3)).toEqual(['2026-12-30', '2026-12-31', '2027-01-01']);
  });

  it('builds local midnight with the right offset (DST aware)', () => {
    expect(startOfDayIso('2026-07-01')).toBe('2026-07-01T00:00:00+02:00');
    expect(startOfDayIso('2026-12-01')).toBe('2026-12-01T00:00:00+01:00');
    expect(startOfDayIso('2026-12-01', 'UTC')).toBe('2026-12-01T00:00:00+00:00');
  });

  it('validates ISO days', () => {
    expect(isIsoDay('2026-10-06')).toBe(true);
    expect(isIsoDay('2026-13-45')).toBe(false);
    expect(isIsoDay('06/10/2026')).toBe(false);
    expect(isIsoDay(3)).toBe(false);
  });

  it('formats days and times', () => {
    expect(formatDay('2026-10-06', 'fr')).toBe('mardi 6 octobre');
    expect(formatTime('2026-10-06T16:30:00Z', 'fr')).toBe('18:30');
  });
});

describe('cursor trail', () => {
  it('goes forward and back', () => {
    const p1 = {};
    expect(hasPreviousPage(p1)).toBe(false);
    const p2 = nextPage(p1, 'c2');
    expect(p2).toEqual({ cursor: 'c2', trail: '' });
    expect(hasPreviousPage(p2)).toBe(true);
    const p3 = nextPage(p2, 'c3');
    expect(p3).toEqual({ cursor: 'c3', trail: '~c2' });
    expect(previousPage(p3)).toEqual({ cursor: 'c2', trail: '' });
    expect(previousPage(previousPage(p3))).toEqual({ cursor: undefined, trail: undefined });
  });
});

describe('cookies', () => {
  afterEach(() => {
    // biome-ignore lint/suspicious/noDocumentCookie: test cleanup.
    for (const name of ['lang', 'theme']) document.cookie = `${name}=; Max-Age=0; Path=/`;
  });

  it('parses preferences with safe defaults', () => {
    expect(parsePrefs()).toEqual({ lang: 'fr', theme: 'light' });
    expect(parsePrefs('en', 'dark')).toEqual({ lang: 'en', theme: 'dark' });
    expect(parsePrefs('de', 'blue')).toEqual({ lang: 'fr', theme: 'light' });
  });

  it('writes and reads cookies', () => {
    writePrefCookie('lang', 'en');
    writePrefCookie('theme', 'dark');
    expect(readDocumentCookie('lang')).toBe('en');
    expect(readDocumentCookie('theme')).toBe('dark');
    expect(readDocumentCookie('missing')).toBeUndefined();
  });
});

describe('safeRedirect', () => {
  it('only accepts intranet paths', () => {
    expect(safeRedirect('/app/projects?x=1')).toBe('/app/projects?x=1');
    expect(safeRedirect('/app')).toBe('/app');
    expect(safeRedirect('//evil.example')).toBe('/app');
    expect(safeRedirect('https://evil.example/app')).toBe('/app');
    expect(safeRedirect('/application')).toBe('/app');
    expect(safeRedirect(undefined)).toBe('/app');
  });
});

describe('loaderSignal', () => {
  it('aborts on timeout or router abort', () => {
    vi.useFakeTimers();
    const ctrl = new AbortController();
    const signal = loaderSignal(ctrl, 50);
    expect(signal.aborted).toBe(false);
    ctrl.abort();
    expect(signal.aborted).toBe(true);
    vi.useRealTimers();
    expect(LOADER_TIMEOUT_MS).toBeGreaterThan(0);
  });
});
