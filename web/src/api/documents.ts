import { enc, http, listPage, type Signal } from './client';
import type {
  DocumentInput,
  DocumentPatch,
  DocumentToSign,
  DocumentVersion,
  MemberDocument,
  PublishInput,
  Signatory,
} from './documentTypes';
import type { SigningSession } from './signingTypes';
import type { PageParams } from './types';

const BASE = '/v1/members/documents';
const path = (id: string, sub = '') => `${BASE}/${enc(id)}${sub}`;

export const listDocuments = (filters: { archived?: boolean } & PageParams, signal?: Signal) =>
  listPage<MemberDocument>(BASE, filters, signal);

export const getDocument = (id: string, signal?: Signal) =>
  http.get<MemberDocument>(path(id), signal);

export const createDocument = (input: DocumentInput) => http.post<MemberDocument>(BASE, input);

export const updateDocument = (id: string, patch: DocumentPatch) =>
  http.patch<MemberDocument>(path(id), patch);

export const listVersions = (id: string, page: PageParams, signal?: Signal) =>
  listPage<DocumentVersion>(path(id, '/versions'), page, signal);

/** Publishes an uploaded PDF as the new version. */
export const publishVersion = (id: string, input: PublishInput) =>
  http.post<MemberDocument>(path(id, '/versions'), input);

export const listSignatories = (
  { id, ...filters }: { id: string; state: 'missing' | 'signed' } & PageParams,
  signal?: Signal,
) => listPage<Signatory>(path(id, '/signatories'), filters, signal);

/** Documents the signed-in member has to sign or signed. */
export const listMyDocuments = (page: PageParams = {}, signal?: Signal) =>
  listPage<DocumentToSign>(`${BASE}/me`, page, signal);

/** Prepares the current version for the signature of the signed-in member. */
export const requestDocumentSignature = (id: string) =>
  http.post<DocumentToSign>(path(id, '/signature'));

export const getDocumentSession = (id: string, signal?: Signal) =>
  http.get<SigningSession>(path(id, '/signature'), signal);

/** Applies the outcome of the signature now. */
export const refreshDocumentSignature = (id: string) =>
  http.post<DocumentToSign>(path(id, '/signature/refresh'));

/** ARN of a document (owner of its PDF files). */
export const documentArn = (id: string) => `atl:members:*:document/${id}`;
