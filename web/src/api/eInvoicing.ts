import { enc, http, listPage, type Signal } from './client';
import { FINANCE_BASE as BASE } from './finance';
import type { Capabilities, Invoice, LifecycleEvent, PlatformReason } from './financeTypes';
import type { PageParams } from './types';

/** What the draft lacks; errors prevent the issuing. */
export interface InvoiceCheck {
  code: string;
  severity: 'error' | 'warning';
}

export interface InvoiceChecks {
  regime?: NonNullable<Invoice['regime']>;
  /** The invoice will be sent to the approved platform. */
  platform: boolean;
  checks: InvoiceCheck[];
}

export interface PlatformStatus {
  configured: boolean;
  healthy: boolean;
  last_run_at?: string;
  pending: number;
  rejected: number;
}

export const RECEIVED_STATUSES = [
  'received',
  'approved',
  'disputed',
  'refused',
  'rejected',
] as const;
export type ReceivedStatus = (typeof RECEIVED_STATUSES)[number];

/** Reason codes of AFNOR XP Z12-012 allowed with a refusal. */
export const REFUSAL_REASONS = [
  'DOUBLON',
  'DOUBLE_FACT',
  'DEST_ERR',
  'TRANSAC_INC',
  'EMMET_INC',
  'CMD_ERR',
  'ADR_ERR',
  'REF_CT_ABSENT',
  'CONTRAT_TERM',
  'TX_TVA_ERR',
  'MONTANTTOTAL_ERR',
  'CALCUL_ERR',
  'NON_CONFORME',
] as const;

/** Reason codes allowed with a dispute; `AUTRE` needs a message. */
export const DISPUTE_REASONS = [
  'LIVR_INCOMP',
  'QUALITE_ERR',
  'QTE_ERR',
  'ART_ERR',
  'PU_ERR',
  'REM_ERR',
  'COORD_BANC_ERR',
  'MODPAI_ERR',
  ...REFUSAL_REASONS,
  'AUTRE',
] as const;
export type AnswerReason = (typeof DISPUTE_REASONS)[number];

export interface ReceivedAnswer {
  status: 'approved' | 'disputed' | 'refused';
  reason?: AnswerReason;
  message?: string;
}

/** Supplier invoice received through the platform. Quantities, prices and rates are decimals. */
export interface ReceivedInvoice {
  id: string;
  version: number;
  status: ReceivedStatus;
  /** Only the file is available. */
  unreadable?: boolean;
  credit_note: boolean;
  file_id?: string;
  /** PDF made by the platform from an XML invoice. */
  readable_file_id?: string;
  supplier_id?: string;
  purchase_id?: string;
  events: LifecycleEvent[];
  /** Why the platform refused the last answer. */
  problems?: PlatformReason[];
  received_at: string;
  updated_at: string;
  capabilities?: Capabilities;
  invoice: {
    number: string;
    type_code?: string;
    issue_date: string;
    due_date?: string;
    currency: string;
    order_reference?: string;
    preceding_number?: string;
    seller: { name: string; siren?: string; vat_number?: string };
    lines: {
      description: string;
      quantity?: string;
      unit_price?: string;
      vat_rate?: string;
      net_cents: number;
    }[];
    net_cents: number;
    vat_cents: number;
    gross_cents: number;
    due_cents: number;
    iban?: string;
  };
}

export const checkInvoice = (id: string, signal?: Signal) =>
  http.get<InvoiceChecks>(`${BASE}/invoices/${enc(id)}/checks`, signal);

/** Sends an issued invoice to the platform (not sent yet, or rejected). */
export const transmitInvoice = (id: string) =>
  http.post<Invoice>(`${BASE}/invoices/${enc(id)}/transmit`);

export const getPlatformStatus = (signal?: Signal) =>
  http.get<PlatformStatus>(`${BASE}/e-invoicing`, signal);

export const listReceivedInvoices = (
  filters: { status?: string; q?: string } & PageParams,
  signal?: Signal,
) => listPage<ReceivedInvoice>(`${BASE}/received-invoices`, filters, signal);

export const getReceivedInvoice = (id: string, signal?: Signal) =>
  http.get<ReceivedInvoice>(`${BASE}/received-invoices/${enc(id)}`, signal);

export const answerReceivedInvoice = (id: string, answer: ReceivedAnswer) =>
  http.post<ReceivedInvoice>(`${BASE}/received-invoices/${enc(id)}/answer`, answer);

/** Makes the invoice the supplier invoice of a received purchase. */
export const attachReceivedInvoice = (id: string, purchaseId: string) =>
  http.post<ReceivedInvoice>(`${BASE}/received-invoices/${enc(id)}/purchase`, {
    purchase_id: purchaseId,
  });
