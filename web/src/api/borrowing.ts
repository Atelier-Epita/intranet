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
} from './borrowingTypes';
import { download, enc, http, listPage, request, type Signal } from './client';
import type { SigningSession } from './signingTypes';
import type { PageParams } from './types';

const BASE = '/v1/borrowing';

/** Sheet ARN, owner of its checkout and return photos and of its signed PDF. */
export function sheetArn(sheet: Pick<Sheet, 'id' | 'site_id'>): string {
  return `atl:borrowing:${sheet.site_id}:sheet/${sheet.id}`;
}

export const listSheets = (filters: SheetFilters & PageParams, signal?: Signal) =>
  listPage<Sheet>(`${BASE}/sheets`, filters, signal);

export const getSheet = (id: string, signal?: Signal) =>
  http.get<Sheet>(`${BASE}/sheets/${enc(id)}`, signal);

export const createSheet = (input: SheetInput) => http.post<Sheet>(`${BASE}/sheets`, input);

export const updateSheet = (id: string, patch: SheetPatch) =>
  http.patch<Sheet>(`${BASE}/sheets/${enc(id)}`, patch);

/** Renders the draft as a PDF and sends it to its borrower for electronic signature. */
export const submitSheet = (id: string) => http.post<Sheet>(`${BASE}/sheets/${enc(id)}/submit`);

/** Signing session of a sheet awaiting signature (the token is a secret of the borrower). */
export const getSigning = (id: string, signal?: Signal) =>
  http.get<SigningSession>(`${BASE}/sheets/${enc(id)}/signing`, signal);

/** Applies the signature outcome now (after the signer finished). */
export const refreshSigning = (id: string) =>
  http.post<Sheet>(`${BASE}/sheets/${enc(id)}/signing/refresh`);

/** Withdraws the signature request: the sheet goes back to draft. */
export const withdrawSigning = (id: string) =>
  http.delete<Sheet>(`${BASE}/sheets/${enc(id)}/signing`);

export const approveSheet = (id: string) => http.post<Sheet>(`${BASE}/sheets/${enc(id)}/approve`);

export const cancelSheet = (id: string) => http.post<Sheet>(`${BASE}/sheets/${enc(id)}/cancel`);

export const returnItems = (id: string, input: ReturnInput) =>
  http.post<Sheet>(`${BASE}/sheets/${enc(id)}/returns`, input);

/** Detects QR codes in photos of the sheet and suggests the matching items. */
export const detectItems = (id: string, fileIds: string[]) =>
  http.post<Detection>(`${BASE}/sheets/${enc(id)}/detect-items`, { file_ids: fileIds });

export const exportSheetsCsv = (filters: SheetFilters) =>
  download(`${BASE}/sheets/export.csv`, 'borrowing-sheets.csv', { query: { ...filters } });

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

export const listPersons = (query: PersonQuery, signal?: Signal) =>
  listPage<Person>(`${BASE}/persons`, query, signal);

export const getPerson = (id: string, signal?: Signal) =>
  http.get<Person>(`${BASE}/persons/${enc(id)}`, signal);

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

export const updatePerson = (id: string, patch: PersonPatch) =>
  http.patch<Person>(`${BASE}/persons/${enc(id)}`, patch);

export function replacePersonPhoto(id: string, photo: Blob): Promise<Person> {
  const body = new FormData();
  body.append('photo', photo, photo instanceof File ? photo.name : 'document.jpg');
  return request(`${BASE}/persons/${enc(id)}/photo`, { method: 'PUT', body });
}

/** Decrypted identity (sensitive, step-up, audited); never cached. */
export const getPersonIdentity = (id: string, signal?: Signal) =>
  request<Identity>(`${BASE}/persons/${enc(id)}/identity`, { signal, cache: 'no-store' });

/** ID document photo streamed by the audited endpoint (never a presigned URL, never cached). */
export async function getPersonPhoto(id: string): Promise<Blob> {
  const res = await download(`${BASE}/persons/${enc(id)}/photo`, 'document', {
    cache: 'no-store',
  });
  return res.blob;
}
