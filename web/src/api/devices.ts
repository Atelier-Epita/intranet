import { enc, http, listPage, type Signal } from './client';
import type {
  AttributionInput,
  Device,
  DeviceCredentials,
  DeviceFilters,
  DeviceInput,
  DevicePatch,
  Job,
  JobFilters,
  JobInput,
  LogInput,
  MoonrakerInput,
  Print,
  PrintFilters,
} from './deviceTypes';
import type { PageParams } from './types';

const BASE = '/v1/devices';

/** Owner ARN of a device's design files (files service). */
export function deviceArn(device: Pick<Device, 'id' | 'site_id'>): string {
  return `atl:devices:${device.site_id}:device/${device.id}`;
}

export const listDevices = (filters: DeviceFilters & PageParams = {}, signal?: Signal) =>
  listPage<Device>(BASE, filters, signal);

export const getDevice = (id: string, signal?: Signal) =>
  http.get<Device>(`${BASE}/${enc(id)}`, signal);

/** Registers a device; the answer holds its API key, shown once. */
export const registerDevice = (input: DeviceInput) => http.post<DeviceCredentials>(BASE, input);

export const updateDevice = (id: string, patch: DevicePatch) =>
  http.patch<Device>(`${BASE}/${enc(id)}`, patch);

export const deleteDevice = (id: string) => http.delete(`${BASE}/${enc(id)}`);

/** Replaces the device API key; the new key is shown once. */
export const rotateCredentials = (id: string) =>
  http.post<DeviceCredentials>(`${BASE}/${enc(id)}/credentials/rotate`);

export const putMoonraker = (id: string, input: MoonrakerInput) =>
  http.put<Device>(`${BASE}/${enc(id)}/moonraker`, input);

export const syncMoonraker = (id: string) =>
  http.post<{ prints: number }>(`${BASE}/${enc(id)}/sync`);

export const submitJob = (id: string, input: JobInput) =>
  http.post<Job>(`${BASE}/${enc(id)}/jobs`, input);

export const logJob = (id: string, input: LogInput) =>
  http.post<Job>(`${BASE}/${enc(id)}/logs`, input);

export const listPrints = (
  id: string,
  { unattributed, ...filters }: PrintFilters & PageParams = {},
  signal?: Signal,
) =>
  listPage<Print>(
    `${BASE}/${enc(id)}/prints`,
    { ...filters, unattributed: unattributed || undefined },
    signal,
  );

/** Jobs of the readable devices, newest first. */
export const listJobs = (filters: JobFilters & PageParams = {}, signal?: Signal) =>
  listPage<Job>(`${BASE}/jobs`, filters, signal);

export const cancelJob = (id: string) => http.post<Job>(`${BASE}/jobs/${enc(id)}/cancel`);

export const retryJob = (id: string) => http.post<Job>(`${BASE}/jobs/${enc(id)}/retry`);

/** Retries the failed stock movements of a manual job. */
export const consumeJob = (id: string) => http.post<Job>(`${BASE}/jobs/${enc(id)}/consume`);

export const getPrint = (id: string, signal?: Signal) =>
  http.get<Print>(`${BASE}/prints/${enc(id)}`, signal);

export const attributePrint = (id: string, input: AttributionInput) =>
  http.put<Print>(`${BASE}/prints/${enc(id)}/attribution`, input);

/** Retries a failed filament stock movement. */
export const consumePrint = (id: string) => http.post<Print>(`${BASE}/prints/${enc(id)}/consume`);
