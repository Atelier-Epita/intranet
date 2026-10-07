import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page } from '../test/app';
import { publicApiUrl } from './config';
import * as api from './events';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

const B = '/v1/events';

describe('events api', () => {
  it('lists events and occurrences with filters', async () => {
    const m = mockApi({ [`GET ${B}`]: page([]), [`GET ${B}/occurrences`]: page([]) });
    await api.listEvents({ site: 'paris', mine: false, limit: 10, cursor: 'c' });
    await api.listOccurrences({ from: 'f', to: 't', project: 'p', mine: true, limit: 200 });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({
      site: 'paris',
      limit: '10',
      cursor: 'c',
    });
    expect(Object.fromEntries(m.calls[1]?.query ?? [])).toEqual({
      from: 'f',
      to: 't',
      project: 'p',
      mine: 'true',
      limit: '200',
    });
  });

  it('sends writes and token calls with the right method, path and body', async () => {
    const m = mockApi({
      [`GET ${B}/e1`]: { id: 'e1' },
      [`POST ${B}`]: { id: 'e1' },
      [`PATCH ${B}/e1`]: { id: 'e1' },
      [`DELETE ${B}/e1`]: noContent(),
      [`GET ${B}/me/calendar-token`]: { created_at: 'x' },
      [`POST ${B}/me/calendar-token`]: { token: 't', url: 'u', created_at: 'x' },
      [`DELETE ${B}/me/calendar-token`]: noContent(),
      [`POST ${B}/calendar/resync`]: { checked: 3 },
    });
    await api.getEvent('e1');
    const input = { title: 'A', starts_at: 's', ends_at: 'e', site_id: 'paris' };
    await api.createEvent(input);
    await api.updateEvent('e1', 3, { title: 'B' });
    await api.deleteEvent('e1', 4);
    expect(await api.getCalendarToken()).toEqual({ created_at: 'x' });
    expect((await api.issueCalendarToken()).url).toBe('u');
    await api.revokeCalendarToken();
    expect(await api.resyncGoogleCalendar()).toEqual({ checked: 3 });
    expect(m.calls.map((c) => `${c.method} ${c.path}`)).toEqual([
      `GET ${B}/e1`,
      `POST ${B}`,
      `PATCH ${B}/e1`,
      `DELETE ${B}/e1`,
      `GET ${B}/me/calendar-token`,
      `POST ${B}/me/calendar-token`,
      `DELETE ${B}/me/calendar-token`,
      `POST ${B}/calendar/resync`,
    ]);
    expect(m.calls[1]?.body).toEqual(input);
    expect(m.calls[2]?.body).toEqual({ title: 'B', version: 3 });
    expect(m.calls[3]?.query.get('version')).toBe('4');
  });

  it('builds the public ICS URL from the browser-facing API URL', () => {
    vi.stubEnv('VITE_API_URL', 'https://api.example.org/');
    expect(publicApiUrl()).toBe('https://api.example.org');
    expect(api.publicCalendarUrl()).toBe('https://api.example.org/v1/public/calendar.ics');
  });
});
