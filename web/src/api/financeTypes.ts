/** Finance API types (`services/finance/openapi.yaml`). Money in cents, rates in basis points. */
import type { Totals } from '../lib/money';
import type { Personalization } from './personalizationTypes';
import type { SigningSession } from './signingTypes';

export type { Totals } from '../lib/money';

export const PARTY_KINDS = ['company', 'individual', 'public_body'] as const;
export type PartyKind = (typeof PARTY_KINDS)[number];

/** Customers or suppliers. */
export type PartyRole = 'customers' | 'suppliers';

export interface Address {
  line1?: string;
  line2?: string;
  postal_code?: string;
  city?: string;
  country?: string;
}

export interface PartyInput {
  kind: PartyKind;
  name: string;
  siren?: string;
  siret?: string;
  vat_number?: string;
  /** Address in the e-invoicing directory, when it is not the SIREN. */
  electronic_address?: string;
  address?: Address;
  emails?: string[];
  phone?: string;
  user_id?: string;
  payment_terms_days?: number;
  notes?: string;
}

export interface Party extends PartyInput {
  id: string;
  version: number;
  account_code?: string;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

/**
 * Line of a document. A child (`parent_id`) follows its parent, at most 4 levels deep, and carries
 * its total quantity.
 */
export interface Line {
  /** Generated when missing. */
  id?: string;
  parent_id?: string;
  /** Catalogue product. */
  product_id?: string;
  order_line_id?: string;
  personalization?: Personalization[];
  /** `adjustment`: deduction (discount, deposit already invoiced) with a negative quantity. */
  kind?: 'adjustment';
  description: string;
  /** Milli-units. */
  quantity: number;
  unit?: string;
  unit_price_cents: number;
  vat_rate_bp: number;
  discount_bp?: number;
  net_cents?: number;
  vat_cents?: number;
}

export const PRINT_OPTIONS = ['tree', 'summary'] as const;

/** Layout of the PDF; the document always keeps the whole tree. */
export interface PrintOptions {
  /** Options under their article, or summed up at the end. */
  options: (typeof PRINT_OPTIONS)[number];
  /** Texts and file names of the personalisation. */
  personalization: boolean;
  /** Final section with each picture once. */
  images: boolean;
}

/** Layout of the documents without a `print` setting. */
export const DEFAULT_PRINT: PrintOptions = { options: 'tree', personalization: true, images: true };

/** Signature request in progress on a quote. */
export interface SigningRequest {
  requested_by: string;
  requested_at: string;
}

/** Signed quote and its certificate (files of the document). */
export interface DocumentSignature {
  file_id: string;
  certificate_file_id?: string;
  signed_at: string;
}

/** Name printed on the document (default: the customer). */
export interface SignatureInput {
  customer_name?: string;
}

/** Progress of a request; `session` is present when the user may hand it over. */
export interface SignatureStatus {
  signers: { role: 'customer'; signed_at?: string; session?: SigningSession }[];
}

export const QUOTE_STATUSES = ['draft', 'sent', 'signed', 'rejected', 'expired'] as const;
export type QuoteStatus = (typeof QUOTE_STATUSES)[number];

export interface QuoteInput {
  site_id: string;
  project_id?: string;
  customer_id?: string;
  /** Sales order (set at creation only). */
  order_id?: string;
  subject?: string;
  lines?: Line[];
  /** Missing on old documents: `DEFAULT_PRINT`. */
  print?: PrintOptions;
  notes?: string;
  valid_until: string;
}

export interface Quote extends QuoteInput {
  capabilities?: Capabilities;
  id: string;
  version: number;
  number?: string;
  status: QuoteStatus;
  totals?: Totals;
  invoice_id?: string;
  created_at: string;
  signing?: SigningRequest;
  signature?: DocumentSignature;
}

export const INVOICE_STATUSES = ['draft', 'issued', 'partially_paid', 'paid'] as const;
export type InvoiceStatus = (typeof INVOICE_STATUSES)[number];
export const OPERATION_CATEGORIES = ['services', 'goods', 'mixed'] as const;
export type OperationCategory = (typeof OPERATION_CATEGORIES)[number];

export interface InvoiceInput {
  site_id: string;
  project_id?: string;
  customer_id?: string;
  /** Sales order (set at creation only). */
  order_id?: string;
  subject?: string;
  lines?: Line[];
  /** Missing on old documents: `DEFAULT_PRINT`. */
  print?: PrintOptions;
  notes?: string;
  service_date?: string;
  operation_category?: OperationCategory;
  vat_exemption_reason?: string;
  payment_terms_days?: number;
}

export interface InvoicePdf {
  state?: 'pending' | 'ready';
  file_id?: string;
  sha256?: string;
  facturx?: boolean;
  attempts?: number;
  last_error?: string;
}

/** Reason given by the platform. */
export interface PlatformReason {
  code?: string;
  message?: string;
}

/** Status of AFNOR XP Z12-012 exchanged about an invoice. */
export interface LifecycleEvent {
  code: string;
  at: string;
  reason?: string;
  message?: string;
  /** Sent by us. */
  outgoing?: boolean;
}

export const TRANSMISSION_STATES = [
  'pending',
  'sent',
  'accepted',
  'rejected',
  'manual',
  'not_configured',
] as const;
export type TransmissionState = (typeof TRANSMISSION_STATES)[number];

/** Follow-up of an issued invoice on the approved platform. */
export interface Transmission {
  state: TransmissionState;
  flow_id?: string;
  sent_at?: string;
  reasons?: PlatformReason[];
  events?: LifecycleEvent[];
}

export interface Invoice extends InvoiceInput {
  capabilities?: Capabilities;
  id: string;
  version: number;
  kind: 'invoice' | 'credit_note';
  status: InvoiceStatus;
  number?: string;
  quote_id?: string;
  /** How the tax administration learns about the invoice. */
  regime?: 'b2b' | 'b2c' | 'b2bint' | 'b2g';
  transmission?: Transmission;
  /** Copy signed before invoices stopped being signed. */
  signature?: DocumentSignature;
  credited_invoice_id?: string;
  credited_number?: string;
  totals?: Totals;
  issue_date?: string;
  due_date?: string;
  paid_cents?: number;
  credited_cents?: number;
  /** Settled by bank transactions matched but not confirmed yet (never exceeds what is left to pay). */
  provisional_paid_cents?: number;
  mentions?: { code: string; text: string }[];
  pdf?: InvoicePdf;
  issued_at?: string;
  created_at?: string;
}

/** Actions the caller may perform on a document (computed by the server per request). */
export type Capabilities = Partial<Record<string, boolean>>;

export interface DocumentFilters {
  site?: string;
  project?: string;
  customer?: string;
  /** One or several statuses, comma separated. */
  status?: string;
  kind?: 'invoice' | 'credit_note';
  /** Search: number, subject, customer name. */
  q?: string;
  /** Invoices only: unpaid and past due (Europe/Paris). */
  overdue?: boolean;
  /** Invoices only: state on the approved platform. */
  transmission?: TransmissionState;
  due_before?: string;
  due_after?: string;
}
