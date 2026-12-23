import { download, enc, http, listPage, type Signal } from './client';
import { FINANCE_BASE } from './finance';
import type { PageParams } from './types';

const BASE = `${FINANCE_BASE}/quote-templates`;

/** Published version of the quote template. */
export interface QuoteTemplate {
  id: string;
  number: number;
  change_note: string;
  published_at: string;
  activated_at: string;
  /** Used by new quotes. */
  current: boolean;
}

export const listQuoteTemplates = (page: PageParams, signal?: Signal) =>
  listPage<QuoteTemplate>(BASE, page, signal);

function form(file: File, note?: string): FormData {
  const body = new FormData();
  body.append('file', file);
  if (note) body.append('change_note', note);
  return body;
}

export const publishQuoteTemplate = (file: File, note: string) =>
  http.post<QuoteTemplate>(BASE, form(file, note));

/** Sample quote printed with an archive not published yet. */
export const previewTemplateFile = (file: File) =>
  download(`${BASE}/preview`, 'modele-devis.pdf', { method: 'POST', body: form(file) });

/** Sample quote printed with a version. */
export const previewQuoteTemplate = (id: string) =>
  download(`${BASE}/${enc(id)}/preview`, 'modele-devis.pdf');

export const downloadQuoteTemplate = (id: string) =>
  download(`${BASE}/${enc(id)}/archive`, 'modele-devis.zip');

export const restoreQuoteTemplate = (id: string) =>
  http.post<QuoteTemplate>(`${BASE}/${enc(id)}/restore`);
