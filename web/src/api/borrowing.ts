import type {
  Detection,
  ExtractedIdentity,
  Identity,
  Person,
  PersonInput,
  PersonPatch,
  PersonStatus,
  ReturnInput,
  Sheet,
  SheetFilters,
  SheetInput,
  SheetPatch,
  SigningSession,
} from './borrowingTypes';
import { type Download, download, pageQuery, request } from './client';
import type { Page, PageParams } from './types';

const BASE = '/v1/borrowing';
const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

/** Sheet ARN, owner of its checkout and return photos and of its signed PDF. */
export function sheetArn(sheet: Pick<Sheet, 'id' | 'site_id'>): string {
  return `atl:borrowing:${sheet.site_id}:sheet/${sheet.id}`;
}

export function listSheets(filters: SheetFilters & PageParams, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<Sheet>>(`${BASE}/sheets`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getSheet(id: string, signal?: Signal): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}`, { signal });
}

export function createSheet(input: SheetInput): Promise<Sheet> {
  return request(`${BASE}/sheets`, { method: 'POST', body: input });
}

export function updateSheet(id: string, patch: SheetPatch): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}`, { method: 'PATCH', body: patch });
}

/** Renders the draft as a PDF and sends it to its borrower for electronic signature. */
export function submitSheet(id: string): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}/submit`, { method: 'POST' });
}

/** Signing session of a sheet awaiting signature (the token is a secret of the borrower). */
export function getSigning(id: string, signal?: Signal): Promise<SigningSession> {
  return request(`${BASE}/sheets/${enc(id)}/signing`, { signal });
}

/** Applies the signature outcome now (after the signer finished). */
export function refreshSigning(id: string): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}/signing/refresh`, { method: 'POST' });
}

/** Withdraws the signature request: the sheet goes back to draft. */
export function withdrawSigning(id: string): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}/signing`, { method: 'DELETE' });
}

export function approveSheet(id: string): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}/approve`, { method: 'POST' });
}

export function cancelSheet(id: string): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}/cancel`, { method: 'POST' });
}

export function returnItems(id: string, input: ReturnInput): Promise<Sheet> {
  return request(`${BASE}/sheets/${enc(id)}/returns`, { method: 'POST', body: input });
}

/** Detects QR codes in photos of the sheet and suggests the matching items. */
export function detectItems(id: string, fileIds: string[]): Promise<Detection> {
  return request(`${BASE}/sheets/${enc(id)}/detect-items`, {
    method: 'POST',
    body: { file_ids: fileIds },
  });
}

export function exportSheetsCsv(filters: SheetFilters): Promise<Download> {
  return download(`${BASE}/sheets/export.csv`, 'borrowing-sheets.csv', { query: { ...filters } });
}

/** Reads the identity fields of an ID document photo; nothing is stored. */
export function extractIdentity(image: Blob, kind = 'auto'): Promise<ExtractedIdentity> {
  const body = new FormData();
  body.append('image', image, image instanceof File ? image.name : 'document.jpg');
  body.append('kind', kind);
  return request(`${BASE}/identity/extract`, { method: 'POST', body, cache: 'no-store' });
}

export interface PersonQuery extends PageParams {
  q?: string;
  status?: PersonStatus;
  site?: string;
}

export function listPersons(query: PersonQuery, signal?: Signal): Promise<Page<Person>> {
  const { limit, cursor, ...rest } = query;
  return request(`${BASE}/persons`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getPerson(id: string, signal?: Signal): Promise<Person> {
  return request(`${BASE}/persons/${enc(id)}`, { signal });
}

/** Registers an external person, with the ID document photo when given (multipart). */
export function createPerson(input: PersonInput, photo?: Blob): Promise<Person> {
  if (!photo) return request(`${BASE}/persons`, { method: 'POST', body: input });
  const body = new FormData();
  for (const [key, value] of Object.entries(input)) {
    if (value !== undefined && value !== '') body.append(key, String(value));
  }
  body.append('photo', photo, photo instanceof File ? photo.name : 'document.jpg');
  return request(`${BASE}/persons`, { method: 'POST', body });
}

export function updatePerson(id: string, patch: PersonPatch): Promise<Person> {
  return request(`${BASE}/persons/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function replacePersonPhoto(id: string, photo: Blob): Promise<Person> {
  const body = new FormData();
  body.append('photo', photo, photo instanceof File ? photo.name : 'document.jpg');
  return request(`${BASE}/persons/${enc(id)}/photo`, { method: 'PUT', body });
}

/** Decrypted identity (sensitive, step-up, audited); never cached. */
export function getPersonIdentity(id: string, signal?: Signal): Promise<Identity> {
  return request(`${BASE}/persons/${enc(id)}/identity`, { signal, cache: 'no-store' });
}

/** ID document photo streamed by the audited endpoint (never a presigned URL, never cached). */
export async function getPersonPhoto(id: string): Promise<Blob> {
  const res = await download(`${BASE}/persons/${enc(id)}/photo`, 'document', {
    cache: 'no-store',
  });
  return res.blob;
}
