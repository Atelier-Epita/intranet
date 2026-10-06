import type { AuditFilters, AuditRecord } from './authzTypes';
import { pageQuery, request } from './client';
import type { Page, PageParams } from './types';

export function listAuditRecords(filters: AuditFilters & PageParams, signal?: AbortSignal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<AuditRecord>>('/v1/audit/records', {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

/** Gets a record verified against the immudb state (409 when verification fails). */
export function getAuditRecord(id: string, signal?: AbortSignal): Promise<AuditRecord> {
  return request(`/v1/audit/records/${encodeURIComponent(id)}`, { signal });
}
