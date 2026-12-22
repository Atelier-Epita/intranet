import type { AuditFilters, AuditRecord } from './authzTypes';
import { enc, http, listPage, type Signal } from './client';
import type { PageParams } from './types';

export const listAuditRecords = (filters: AuditFilters & PageParams, signal?: Signal) =>
  listPage<AuditRecord>('/v1/audit/records', filters, signal);

/** Gets a record verified against the immudb state (409 when verification fails). */
export const getAuditRecord = (id: string, signal?: Signal) =>
  http.get<AuditRecord>(`/v1/audit/records/${enc(id)}`, signal);
