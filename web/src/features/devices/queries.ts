import type { DeviceKind, JobStatus } from '../../api/deviceTypes';
import type { StatusTone } from '../../components/StatusBadge';

/** Query keys of the devices module. */
export const deviceKeys = {
  all: ['devices'] as const,
  lists: () => ['devices', 'list'] as const,
  detail: (id: string) => ['devices', 'detail', id] as const,
  jobs: () => ['devices', 'jobs'] as const,
  prints: (id: string) => ['devices', 'prints', id] as const,
};

export const PAGE_SIZE = 25;

/** Kinds served by an agent (heartbeat and job polling). */
export const AGENT_KINDS: readonly DeviceKind[] = ['label_printer', 'raspberry_pi', 'other'];

/** Kinds with a design file library and manual job logs. */
export const LIBRARY_KINDS: readonly DeviceKind[] = ['cutter', 'embroidery', 'other'];

/** Kinds accepting generic jobs. */
export const GENERIC_KINDS: readonly DeviceKind[] = ['raspberry_pi', 'other'];

/** Jobs that can still be cancelled. */
export function cancellable(status: JobStatus): boolean {
  return status === 'queued' || status === 'delivered';
}

/** Agent jobs that can be queued again. */
export function retryable(status: JobStatus, type: string): boolean {
  return type !== 'manual' && (status === 'failed' || status === 'cancelled');
}

/** Badge tone of a device, job, print or stock status. */
export function statusTone(status: string): StatusTone {
  if (['online', 'done', 'completed'].includes(status)) return 'success';
  if (['error', 'failed', 'interrupted'].includes(status)) return 'error';
  if (['running', 'in_progress'].includes(status)) return 'brand';
  if (['delivered'].includes(status)) return 'blue';
  if (['pending'].includes(status)) return 'warning';
  return 'gray';
}

/** Parses a JSON object payload; returns an error code when it is not a JSON object. */
export function parsePayload(raw: string): { payload?: Record<string, unknown>; error?: string } {
  if (new TextEncoder().encode(raw).length > 16 * 1024) return { error: 'max' };
  try {
    const value: unknown = JSON.parse(raw || '{}');
    if (value === null || typeof value !== 'object' || Array.isArray(value)) {
      return { error: 'format' };
    }
    return { payload: value as Record<string, unknown> };
  } catch {
    return { error: 'format' };
  }
}

/** Validates a Moonraker URL (http or https). */
export function validMoonrakerUrl(url: string): boolean {
  try {
    const u = new URL(url);
    return u.protocol === 'http:' || u.protocol === 'https:';
  } catch {
    return false;
  }
}
