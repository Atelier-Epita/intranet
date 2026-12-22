import { expect, it, vi } from 'vitest';
import { expectRequests } from '../test/endpoints';
import { publicApiUrl } from './config';
import * as api from './events';

const E = '/v1/events';

it('calls the event and calendar token endpoints', () => {
  const input = { title: 'A', starts_at: 's', ends_at: 'e', site_id: 'paris' };
  const range = { from: 'f', to: 't' };
  return expectRequests([
    [
      () => api.listOccurrences({ ...range, project: 'p', mine: true, limit: 200 }),
      `GET ${E}/occurrences`,
      undefined,
      { ...range, project: 'p', mine: 'true', limit: '200' },
    ],
    [
      () => api.listOccurrences({ ...range, mine: false }),
      `GET ${E}/occurrences`,
      undefined,
      range,
    ],
    [() => api.getEvent('e1'), `GET ${E}/e1`],
    [() => api.createEvent(input), `POST ${E}`, input],
    [() => api.updateEvent('e1', 3, { title: 'B' }), `PATCH ${E}/e1`, { title: 'B', version: 3 }],
    [() => api.deleteEvent('e1', 4), `DELETE ${E}/e1`, undefined, { version: '4' }],
    [() => api.getCalendarToken(), `GET ${E}/me/calendar-token`],
    [() => api.issueCalendarToken(), `POST ${E}/me/calendar-token`],
    [() => api.revokeCalendarToken(), `DELETE ${E}/me/calendar-token`],
  ]);
});

it('builds the public ICS URL from the browser-facing API URL', () => {
  vi.stubEnv('VITE_API_URL', 'https://api.example.org/');
  expect(publicApiUrl()).toBe('https://api.example.org');
  expect(api.publicCalendarUrl()).toBe('https://api.example.org/v1/public/calendar.ics');
});
