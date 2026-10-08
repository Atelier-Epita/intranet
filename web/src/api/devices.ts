import { pageQuery, request } from './client';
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
import type { Page, PageParams } from './types';

const BASE = '/v1/devices';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

/** Owner ARN of a device's design files (files service). */
export function deviceArn(device: Pick<Device, 'id' | 'site_id'>): string {
  return `atl:devices:${device.site_id}:device/${device.id}`;
}

export function listDevices(filters: DeviceFilters & PageParams = {}, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<Device>>(BASE, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getDevice(id: string, signal?: Signal): Promise<Device> {
  return request(`${BASE}/${enc(id)}`, { signal });
}

/** Registers a device; the answer holds its API key, shown once. */
export function registerDevice(input: DeviceInput): Promise<DeviceCredentials> {
  return request(BASE, { method: 'POST', body: input });
}

export function updateDevice(id: string, patch: DevicePatch): Promise<Device> {
  return request(`${BASE}/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deleteDevice(id: string): Promise<void> {
  return request(`${BASE}/${enc(id)}`, { method: 'DELETE' });
}

/** Replaces the device API key; the new key is shown once. */
export function rotateCredentials(id: string): Promise<DeviceCredentials> {
  return request(`${BASE}/${enc(id)}/credentials/rotate`, { method: 'POST' });
}

export function putMoonraker(id: string, input: MoonrakerInput): Promise<Device> {
  return request(`${BASE}/${enc(id)}/moonraker`, { method: 'PUT', body: input });
}

export function syncMoonraker(id: string): Promise<{ prints: number }> {
  return request(`${BASE}/${enc(id)}/sync`, { method: 'POST' });
}

export function submitJob(id: string, input: JobInput): Promise<Job> {
  return request(`${BASE}/${enc(id)}/jobs`, { method: 'POST', body: input });
}

export function logJob(id: string, input: LogInput): Promise<Job> {
  return request(`${BASE}/${enc(id)}/logs`, { method: 'POST', body: input });
}

export function listPrints(id: string, filters: PrintFilters & PageParams = {}, signal?: Signal) {
  const { limit, cursor, status, unattributed } = filters;
  return request<Page<Print>>(`${BASE}/${enc(id)}/prints`, {
    query: { status, unattributed: unattributed || undefined, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

/** Jobs of the readable devices, newest first. */
export function listJobs(filters: JobFilters & PageParams = {}, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<Job>>(`${BASE}/jobs`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getJob(id: string, signal?: Signal): Promise<Job> {
  return request(`${BASE}/jobs/${enc(id)}`, { signal });
}

export function cancelJob(id: string): Promise<Job> {
  return request(`${BASE}/jobs/${enc(id)}/cancel`, { method: 'POST' });
}

export function retryJob(id: string): Promise<Job> {
  return request(`${BASE}/jobs/${enc(id)}/retry`, { method: 'POST' });
}

/** Retries the failed stock movements of a manual job. */
export function consumeJob(id: string): Promise<Job> {
  return request(`${BASE}/jobs/${enc(id)}/consume`, { method: 'POST' });
}

export function getPrint(id: string, signal?: Signal): Promise<Print> {
  return request(`${BASE}/prints/${enc(id)}`, { signal });
}

export function attributePrint(id: string, input: AttributionInput): Promise<Print> {
  return request(`${BASE}/prints/${enc(id)}/attribution`, { method: 'PUT', body: input });
}

/** Retries a failed filament stock movement. */
export function consumePrint(id: string): Promise<Print> {
  return request(`${BASE}/prints/${enc(id)}/consume`, { method: 'POST' });
}
