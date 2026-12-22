import { expect, it } from 'vitest';
import { expectRequests } from '../test/endpoints';
import * as api from './devices';

const D = '/v1/devices';

it('builds the device ARN', () => {
  expect(api.deviceArn({ id: 'D1', site_id: 'paris' })).toBe('atl:devices:paris:device/D1');
});

it('calls the device endpoints', () => {
  const device = { kind: 'other', name: 'Pi', site_id: 'paris' } as const;
  const moonraker = { url: 'http://p', enabled: true };
  const attribution = { user_id: 'u', consume_filament: true };
  return expectRequests([
    [
      () => api.listDevices({ site: 'paris', kind: 'printer_3d', status: '', limit: 5 }),
      `GET ${D}`,
      undefined,
      { site: 'paris', kind: 'printer_3d', limit: '5' },
    ],
    [() => api.getDevice('D1'), `GET ${D}/D1`],
    [() => api.registerDevice(device), `POST ${D}`, device],
    [() => api.updateDevice('D1', { disabled: true }), `PATCH ${D}/D1`, { disabled: true }],
    [() => api.deleteDevice('D1'), `DELETE ${D}/D1`],
    [() => api.rotateCredentials('D1'), `POST ${D}/D1/credentials/rotate`],
    [() => api.putMoonraker('D1', moonraker), `PUT ${D}/D1/moonraker`, moonraker],
    [() => api.syncMoonraker('D1'), `POST ${D}/D1/sync`],
    [() => api.submitJob('D1', { payload: { a: 1 } }), `POST ${D}/D1/jobs`, { payload: { a: 1 } }],
    [() => api.logJob('D1', { notes: 'n' }), `POST ${D}/D1/logs`, { notes: 'n' }],
    [() => api.cancelJob('J1'), `POST ${D}/jobs/J1/cancel`],
    [() => api.retryJob('J1'), `POST ${D}/jobs/J1/retry`],
    [() => api.consumeJob('J1'), `POST ${D}/jobs/J1/consume`],
    [() => api.getPrint('P1'), `GET ${D}/prints/P1`],
    [() => api.attributePrint('P1', attribution), `PUT ${D}/prints/P1/attribution`, attribution],
    [() => api.consumePrint('P1'), `POST ${D}/prints/P1/consume`],
    [
      () => api.listPrints('D1', { unattributed: true, status: 'completed', cursor: 'c' }),
      `GET ${D}/D1/prints`,
      undefined,
      { unattributed: 'true', status: 'completed', cursor: 'c' },
    ],
    [() => api.listPrints('D1', { unattributed: false }), `GET ${D}/D1/prints`],
    [
      () => api.listJobs({ type: 'label', status: 'queued,failed', site: 'paris' }),
      `GET ${D}/jobs`,
      undefined,
      { type: 'label', status: 'queued,failed', site: 'paris' },
    ],
  ]);
});
