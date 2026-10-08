import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { jsonResponse } from '../test/render';
import * as api from './devices';

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
  fetchMock.mockImplementation(async () => jsonResponse({ items: [] }));
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

function last(): { method: string; path: string; query: Record<string, string>; body: unknown } {
  const [url, init] = fetchMock.mock.calls.at(-1) ?? [];
  const u = new URL(String(url));
  const raw = init?.body;
  return {
    method: init?.method ?? 'GET',
    path: u.pathname,
    query: Object.fromEntries(u.searchParams),
    body: typeof raw === 'string' ? JSON.parse(raw) : undefined,
  };
}

describe('devices api', () => {
  it('builds the device ARN', () => {
    expect(api.deviceArn({ id: 'D1', site_id: 'paris' })).toBe('atl:devices:paris:device/D1');
  });

  it('lists devices with filters, skipping empty values', async () => {
    await api.listDevices({ site: 'paris', kind: 'printer_3d', status: '', limit: 5 });
    expect(last()).toMatchObject({
      method: 'GET',
      path: '/v1/devices',
      query: { site: 'paris', kind: 'printer_3d', limit: '5' },
    });
  });

  it('calls every device endpoint', async () => {
    const cases: [() => Promise<unknown>, string, string, unknown?][] = [
      [() => api.getDevice('D1'), 'GET', '/v1/devices/D1'],
      [
        () => api.registerDevice({ kind: 'other', name: 'Pi', site_id: 'paris' }),
        'POST',
        '/v1/devices',
        { kind: 'other', name: 'Pi', site_id: 'paris' },
      ],
      [
        () => api.updateDevice('D1', { disabled: true }),
        'PATCH',
        '/v1/devices/D1',
        { disabled: true },
      ],
      [() => api.deleteDevice('D1'), 'DELETE', '/v1/devices/D1'],
      [() => api.rotateCredentials('D1'), 'POST', '/v1/devices/D1/credentials/rotate'],
      [
        () => api.putMoonraker('D1', { url: 'http://p', enabled: true }),
        'PUT',
        '/v1/devices/D1/moonraker',
        { url: 'http://p', enabled: true },
      ],
      [() => api.syncMoonraker('D1'), 'POST', '/v1/devices/D1/sync'],
      [() => api.submitJob('D1', { payload: { a: 1 } }), 'POST', '/v1/devices/D1/jobs'],
      [() => api.logJob('D1', { notes: 'n' }), 'POST', '/v1/devices/D1/logs', { notes: 'n' }],
      [() => api.getJob('J1'), 'GET', '/v1/devices/jobs/J1'],
      [() => api.cancelJob('J1'), 'POST', '/v1/devices/jobs/J1/cancel'],
      [() => api.retryJob('J1'), 'POST', '/v1/devices/jobs/J1/retry'],
      [() => api.consumeJob('J1'), 'POST', '/v1/devices/jobs/J1/consume'],
      [() => api.getPrint('P1'), 'GET', '/v1/devices/prints/P1'],
      [
        () => api.attributePrint('P1', { user_id: 'u', consume_filament: true }),
        'PUT',
        '/v1/devices/prints/P1/attribution',
        { user_id: 'u', consume_filament: true },
      ],
      [() => api.consumePrint('P1'), 'POST', '/v1/devices/prints/P1/consume'],
    ];
    for (const [call, method, path, body] of cases) {
      await call();
      expect(last()).toMatchObject({ method, path, ...(body ? { body } : {}) });
    }
  });

  it('lists prints and jobs with their filters', async () => {
    await api.listPrints('D1', { unattributed: true, status: 'completed', cursor: 'c' });
    expect(last()).toMatchObject({
      path: '/v1/devices/D1/prints',
      query: { unattributed: 'true', status: 'completed', cursor: 'c' },
    });
    await api.listPrints('D1', { unattributed: false });
    expect(last().query).toEqual({});
    await api.listJobs({ type: 'label', status: 'queued,failed', site: 'paris' });
    expect(last()).toMatchObject({
      path: '/v1/devices/jobs',
      query: { type: 'label', status: 'queued,failed', site: 'paris' },
    });
  });
});
