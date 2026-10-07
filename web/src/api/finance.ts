import { type Download, download, pageQuery, type QueryValue, request } from './client';
import type { FinanceSettings } from './financeOpsTypes';
import type {
  DocumentFilters,
  Invoice,
  InvoiceInput,
  Line,
  Party,
  PartyInput,
  PartyKind,
  PartyRole,
  Quote,
  QuoteInput,
  QuoteStatus,
} from './financeTypes';
import type { Page, PageParams } from './types';

export const FINANCE_BASE = '/v1/finance';
const BASE = FINANCE_BASE;
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

/** GET of a cursor page with filters (empty values skipped). */
export function listPage<T>(
  path: string,
  filters: object & PageParams,
  signal?: Signal,
): Promise<Page<T>> {
  const { limit, cursor, ...rest } = filters as Record<string, QueryValue> & PageParams;
  return request(`${BASE}${path}`, { query: { ...rest, ...pageQuery({ limit, cursor }) }, signal });
}

export function getFinanceSettings(signal?: Signal): Promise<FinanceSettings> {
  return request(`${BASE}/settings`, { signal });
}

export function putFinanceSettings(settings: FinanceSettings): Promise<FinanceSettings> {
  return request(`${BASE}/settings`, { method: 'PUT', body: settings });
}

// Customers and suppliers.

export function listParties(
  role: PartyRole,
  filters: { q?: string; kind?: PartyKind; user_id?: string } & PageParams,
  signal?: Signal,
) {
  return listPage<Party>(`/${role}`, filters, signal);
}

export function getParty(role: PartyRole, id: string, signal?: Signal): Promise<Party> {
  return request(`${BASE}/${role}/${enc(id)}`, { signal });
}

export function createParty(role: PartyRole, input: PartyInput): Promise<Party> {
  return request(`${BASE}/${role}`, { method: 'POST', body: input });
}

export function updateParty(role: PartyRole, id: string, input: PartyInput): Promise<Party> {
  return request(`${BASE}/${role}/${enc(id)}`, { method: 'PUT', body: input });
}

export function deleteParty(role: PartyRole, id: string): Promise<void> {
  return request(`${BASE}/${role}/${enc(id)}`, { method: 'DELETE' });
}

// Quotes.

export function listQuotes(filters: DocumentFilters & PageParams, signal?: Signal) {
  return listPage<Quote>('/quotes', filters, signal);
}

export function getQuote(id: string, signal?: Signal): Promise<Quote> {
  return request(`${BASE}/quotes/${enc(id)}`, { signal });
}

export function createQuote(input: QuoteInput): Promise<Quote> {
  return request(`${BASE}/quotes`, { method: 'POST', body: input });
}

export function updateQuote(id: string, input: QuoteInput): Promise<Quote> {
  return request(`${BASE}/quotes/${enc(id)}`, { method: 'PATCH', body: input });
}

export function deleteQuote(id: string): Promise<void> {
  return request(`${BASE}/quotes/${enc(id)}`, { method: 'DELETE' });
}

export function changeQuoteStatus(id: string, status: QuoteStatus): Promise<Quote> {
  return request(`${BASE}/quotes/${enc(id)}/status`, { method: 'POST', body: { status } });
}

/** Converts an accepted quote into a draft invoice. */
export function convertQuote(id: string): Promise<{ quote: Quote; invoice: Invoice }> {
  return request(`${BASE}/quotes/${enc(id)}/convert`, { method: 'POST' });
}

export function quotePdf(id: string): Promise<Download> {
  return download(`${BASE}/quotes/${enc(id)}/pdf`, `devis-${id}.pdf`, { cache: 'no-store' });
}

// Invoices and credit notes.

export function listInvoices(filters: DocumentFilters & PageParams, signal?: Signal) {
  return listPage<Invoice>('/invoices', filters, signal);
}

export function getInvoice(id: string, signal?: Signal): Promise<Invoice> {
  return request(`${BASE}/invoices/${enc(id)}`, { signal });
}

export function createInvoice(input: InvoiceInput): Promise<Invoice> {
  return request(`${BASE}/invoices`, { method: 'POST', body: input });
}

export function updateInvoice(id: string, input: InvoiceInput): Promise<Invoice> {
  return request(`${BASE}/invoices/${enc(id)}`, { method: 'PATCH', body: input });
}

export function deleteInvoice(id: string): Promise<void> {
  return request(`${BASE}/invoices/${enc(id)}`, { method: 'DELETE' });
}

/** Issues a draft: assigns the definitive number, freezes it (sensitive). */
export function issueInvoice(id: string): Promise<Invoice> {
  return request(`${BASE}/invoices/${enc(id)}/issue`, { method: 'POST' });
}

/** Retries the PDF archiving of an issued invoice. */
export function archiveInvoice(id: string): Promise<Invoice> {
  return request(`${BASE}/invoices/${enc(id)}/archive`, { method: 'POST' });
}

/** Drafts a credit note (whole invoice when `lines` is empty). */
export function createCreditNote(
  id: string,
  input: { lines?: Line[]; reason?: string },
): Promise<Invoice> {
  return request(`${BASE}/invoices/${enc(id)}/credit-notes`, { method: 'POST', body: input });
}

export function invoicePdf(id: string): Promise<Download> {
  return download(`${BASE}/invoices/${enc(id)}/pdf`, `facture-${id}.pdf`, { cache: 'no-store' });
}

export function invoiceFacturX(id: string): Promise<Download> {
  return download(`${BASE}/invoices/${enc(id)}/facturx.xml`, `facture-${id}.xml`, {
    cache: 'no-store',
  });
}

/** ARN of a finance resource (files owner). */
export function financeArn(site: string, type: string, id: string): string {
  return `atl:finance:${site}:${type}/${id}`;
}
