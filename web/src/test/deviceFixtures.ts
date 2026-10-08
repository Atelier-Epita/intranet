import type { Device, Job, Print } from '../api/deviceTypes';
import { sites } from './fixtures';

export function device(overrides: Partial<Device> = {}): Device {
  return {
    id: 'D1',
    kind: 'label_printer',
    name: 'Brother QL',
    site_id: 'paris',
    model: 'QL-820',
    status: 'online',
    last_seen_at: '2026-10-08T08:00:00Z',
    metadata: { agent_version: '1.0.0' },
    key_prefix: 'abcd1234',
    created_at: '2026-10-01T08:00:00Z',
    version: 3,
    ...overrides,
  };
}

export function job(overrides: Partial<Job> = {}): Job {
  return {
    id: 'J1',
    device_id: 'D1',
    site_id: 'paris',
    type: 'label',
    status: 'queued',
    payload: { short_code: 'A-7K2', copies: 2 },
    attempts: 0,
    created_at: '2026-10-08T08:00:00Z',
    ...overrides,
  };
}

export function print(overrides: Partial<Print> = {}): Print {
  return {
    id: 'P1',
    device_id: 'D3',
    site_id: 'paris',
    moonraker_job_id: '000042',
    filename: 'benchy.gcode',
    status: 'completed',
    started_at: '2026-10-07T10:00:00Z',
    filament_used_mm: 4200,
    ...overrides,
  };
}

/** A Moonraker printer with a mapped filament spool. */
export const printer = device({
  id: 'D3',
  kind: 'printer_3d',
  name: 'Voron',
  model: 'Voron 2.4',
  moonraker: {
    url: 'http://voron.local:7125',
    enabled: true,
    has_api_key: true,
    filament_item_id: 'IT1',
    last_sync_at: '2026-10-08T08:00:00Z',
    last_error: 'unreachable',
  },
  printer: {
    state: 'printing',
    filename: 'benchy.gcode',
    progress: 0.42,
    extruder_temp: 215.3,
    extruder_target: 215,
    bed_temp: 60,
    bed_target: 60,
  },
});

export const deviceBase = {
  'GET /v1/authz/settings/sites': { items: sites },
};
