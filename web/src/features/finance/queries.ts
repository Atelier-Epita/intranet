import type { ReceivedStatus } from '../../api/eInvoicing';
import type { ExpenseStatus, PurchaseStatus } from '../../api/financeOpsTypes';
import type { Invoice, InvoiceStatus, QuoteStatus } from '../../api/financeTypes';
import type { StatusTone } from '../../components/StatusBadge';
import { isoDay } from '../../lib/dates';

/** Query keys of the finance module. */
export const financeKeys = {
  all: ['finance'] as const,
  list: (kind: string) => ['finance', kind, 'list'] as const,
  detail: (kind: string, id: string) => ['finance', kind, 'detail', id] as const,
  settings: () => ['finance', 'settings'] as const,
  platform: () => ['finance', 'platform'] as const,
  quoteTemplates: () => ['finance', 'quote-templates'] as const,
};

export const bankKeys = {
  all: ['bank'] as const,
  list: (kind: string) => ['bank', kind] as const,
};

/** Quote statuses reachable through the status endpoint (services/finance quote.go). */
export const QUOTE_TRANSITIONS: Record<QuoteStatus, readonly Exclude<QuoteStatus, 'signed'>[]> = {
  draft: ['sent'],
  sent: ['draft', 'rejected', 'expired'], // signed by the customer only
  expired: ['draft'],
  rejected: ['draft'],
  signed: [],
};

type Status = QuoteStatus | InvoiceStatus | PurchaseStatus | ExpenseStatus;

const ERROR = new Set<string>(['rejected', 'cancelled', 'expired', 'error']);
const SUCCESS = new Set<string>(['signed', 'paid', 'reimbursed', 'received', 'matched', 'active']);
const BRAND = new Set<string>([
  'sent',
  'issued',
  'partially_paid',
  'requested',
  'submitted',
  'approved',
  'ordered',
  'partially_received',
  'invoiced',
  'suggested',
  'pending',
]);

const RECEIVED: Record<ReceivedStatus, StatusTone> = {
  received: 'brand',
  approved: 'success',
  disputed: 'warning',
  refused: 'gray',
  rejected: 'error',
};

/** Badge tone of an invoice received from a supplier. */
export function receivedTone(status: string): StatusTone {
  return RECEIVED[status as ReceivedStatus] ?? 'gray';
}

/** Badge tone of a document status. */
export function statusTone(status: Status | string): StatusTone {
  if (ERROR.has(status)) return 'error';
  if (SUCCESS.has(status)) return 'success';
  if (BRAND.has(status)) return 'brand';
  return 'gray';
}

/** Amount left to pay on an invoice (gross − payments − credit notes). */
export function amountDue(inv: Pick<Invoice, 'totals' | 'paid_cents' | 'credited_cents'>) {
  return Math.max(
    0,
    (inv.totals?.gross_cents ?? 0) - (inv.paid_cents ?? 0) - (inv.credited_cents ?? 0),
  );
}

/** How much of the amount due provisionally matched bank transactions cover, if any. */
export function provisionalCover(inv: Invoice): 'full' | 'partial' | undefined {
  const provisional = inv.provisional_paid_cents ?? 0;
  if (provisional <= 0 || inv.kind === 'credit_note') return undefined;
  return provisional >= amountDue(inv) ? 'full' : 'partial';
}

/** Today in the association time zone (YYYY-MM-DD). */
export function today(): string {
  return isoDay(new Date());
}

/** True for an issued, unsettled invoice past its due date that no provisional match covers. */
export function isOverdue(inv: Invoice, day = today()): boolean {
  return (
    inv.kind !== 'credit_note' &&
    (inv.status === 'issued' || inv.status === 'partially_paid') &&
    Boolean(inv.due_date) &&
    (inv.due_date ?? '') < day &&
    provisionalCover(inv) !== 'full'
  );
}

/** Current civil year. */
export function currentYear(): number {
  return Number(today().slice(0, 4));
}
