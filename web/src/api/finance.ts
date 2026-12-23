import { download, enc, http, listPage, type Signal } from './client';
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
  PrintOptions,
  Quote,
  QuoteInput,
  QuoteStatus,
  SignatureInput,
  SignatureStatus,
} from './financeTypes';
import type { PageParams } from './types';

export const FINANCE_BASE = '/v1/finance';
const BASE = FINANCE_BASE;

export const getFinanceSettings = (signal?: Signal) =>
  http.get<FinanceSettings>(`${BASE}/settings`, signal);

export const putFinanceSettings = (settings: FinanceSettings) =>
  http.put<FinanceSettings>(`${BASE}/settings`, settings);

// Customers and suppliers.

export const listParties = (
  role: PartyRole,
  filters: { q?: string; kind?: PartyKind; user_id?: string } & PageParams,
  signal?: Signal,
) => listPage<Party>(`${BASE}/${role}`, filters, signal);

export const getParty = (role: PartyRole, id: string, signal?: Signal) =>
  http.get<Party>(`${BASE}/${role}/${enc(id)}`, signal);

export const createParty = (role: PartyRole, input: PartyInput) =>
  http.post<Party>(`${BASE}/${role}`, input);

export const updateParty = (role: PartyRole, id: string, input: PartyInput) =>
  http.put<Party>(`${BASE}/${role}/${enc(id)}`, input);

export const deleteParty = (role: PartyRole, id: string) =>
  http.delete(`${BASE}/${role}/${enc(id)}`);

// Quotes.

export const listQuotes = (filters: DocumentFilters & PageParams, signal?: Signal) =>
  listPage<Quote>(`${BASE}/quotes`, filters, signal);

export const getQuote = (id: string, signal?: Signal) =>
  http.get<Quote>(`${BASE}/quotes/${enc(id)}`, signal);

export const createQuote = (input: QuoteInput) => http.post<Quote>(`${BASE}/quotes`, input);

export const updateQuote = (id: string, input: QuoteInput) =>
  http.patch<Quote>(`${BASE}/quotes/${enc(id)}`, input);

export const deleteQuote = (id: string) => http.delete(`${BASE}/quotes/${enc(id)}`);

export const changeQuoteStatus = (id: string, status: QuoteStatus) =>
  http.post<Quote>(`${BASE}/quotes/${enc(id)}/status`, { status });

/** Converts a signed quote into a draft invoice. */
export const convertQuote = (id: string) =>
  http.post<{ quote: Quote; invoice: Invoice }>(`${BASE}/quotes/${enc(id)}/convert`);

/** PDF of a quote; `print` tries another layout (drafts only). */
export const quotePdf = (id: string, print?: Partial<PrintOptions>) =>
  download(`${BASE}/quotes/${enc(id)}/pdf`, `quote-${id}.pdf`, {
    cache: 'no-store',
    query: { ...print },
  });

/** PDF of a quote form not saved yet; `id` is the draft being edited, whose files are shown. */
export const previewQuote = (input: QuoteInput & { id?: string }) => preview('quotes', input);

// Invoices and credit notes.

export const listInvoices = (filters: DocumentFilters & PageParams, signal?: Signal) =>
  listPage<Invoice>(`${BASE}/invoices`, filters, signal);

export const getInvoice = (id: string, signal?: Signal) =>
  http.get<Invoice>(`${BASE}/invoices/${enc(id)}`, signal);

export const createInvoice = (input: InvoiceInput) => http.post<Invoice>(`${BASE}/invoices`, input);

export const updateInvoice = (id: string, input: InvoiceInput) =>
  http.patch<Invoice>(`${BASE}/invoices/${enc(id)}`, input);

export const deleteInvoice = (id: string) => http.delete(`${BASE}/invoices/${enc(id)}`);

/** Issues a draft: assigns the definitive number, freezes it (sensitive). */
export const issueInvoice = (id: string) => http.post<Invoice>(`${BASE}/invoices/${enc(id)}/issue`);

/** Retries the PDF archiving of an issued invoice. */
export const archiveInvoice = (id: string) =>
  http.post<Invoice>(`${BASE}/invoices/${enc(id)}/archive`);

/** Drafts a credit note (whole invoice when `lines` is empty). */
export const createCreditNote = (id: string, input: { lines?: Line[]; reason?: string }) =>
  http.post<Invoice>(`${BASE}/invoices/${enc(id)}/credit-notes`, input);

/** PDF of an invoice; `print` tries another layout (drafts only). */
export const invoicePdf = (id: string, print?: Partial<PrintOptions>) =>
  download(`${BASE}/invoices/${enc(id)}/pdf`, `invoice-${id}.pdf`, {
    cache: 'no-store',
    query: { ...print },
  });

export const invoiceFacturX = (id: string) =>
  download(`${BASE}/invoices/${enc(id)}/facturx.xml`, `invoice-${id}.xml`, {
    cache: 'no-store',
  });

/** PDF of an invoice form not saved yet; `id` is the draft being edited, whose files are shown. */
export const previewInvoice = (input: InvoiceInput & { id?: string }) => preview('invoices', input);

const preview = (kind: SignableKind, body: unknown) =>
  download(`${BASE}/${kind}/preview`, 'preview.pdf', { method: 'POST', body, cache: 'no-store' });

// Electronic signature of quotes and issued invoices.

export type SignableKind = 'quotes' | 'invoices';

const signaturePath = (kind: SignableKind, id: string) => `${BASE}/${kind}/${enc(id)}/signature`;

export const requestSignature = (kind: SignableKind, id: string, input: SignatureInput) =>
  http.post<Quote | Invoice>(signaturePath(kind, id), input);

export const getSignatureStatus = (kind: SignableKind, id: string, signal?: Signal) =>
  http.get<SignatureStatus>(signaturePath(kind, id), signal);

/** Applies the outcome of the signature now. */
export const refreshSignature = (kind: SignableKind, id: string) =>
  http.post<Quote | Invoice>(`${signaturePath(kind, id)}/refresh`);

export const withdrawSignature = (kind: SignableKind, id: string) =>
  http.delete<Quote | Invoice>(signaturePath(kind, id));

/** ARN of a finance resource (files owner). */
export function financeArn(site: string, type: string, id: string): string {
  return `atl:finance:${site}:${type}/${id}`;
}
