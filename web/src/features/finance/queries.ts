import type { ExpenseStatus, PurchaseStatus } from '../../api/financeOpsTypes';
import type { Invoice, InvoiceStatus, QuoteStatus } from '../../api/financeTypes';
import { isoDay } from '../../lib/dates';

/** Query keys of the finance module. */
export const financeKeys = {
  all: ['finance'] as const,
  list: (kind: string) => ['finance', kind, 'list'] as const,
  detail: (kind: string, id: string) => ['finance', kind, 'detail', id] as const,
  settings: () => ['finance', 'settings'] as const,
};

export const bankKeys = {
  all: ['bank'] as const,
  list: (kind: string) => ['bank', kind] as const,
};

export const PAGE_SIZE = 25;

/** Quote statuses reachable through the status endpoint (services/finance quote.go). */
export const QUOTE_TRANSITIONS: Record<QuoteStatus, readonly QuoteStatus[]> = {
  brouillon: ['envoye'],
  envoye: ['brouillon', 'accepte', 'refuse', 'expire'],
  expire: ['brouillon'],
  refuse: ['brouillon'],
  accepte: [],
};

type Status = QuoteStatus | InvoiceStatus | PurchaseStatus | ExpenseStatus;

const DANGER = new Set<string>(['refuse', 'refusee', 'annulee', 'expire']);
const ACCENT = new Set<string>([
  'envoye',
  'emise',
  'partiellement_payee',
  'demande',
  'soumise',
  'approuvee',
  'commandee',
]);

/** Badge class of a document status. */
export function statusClass(status: Status | string): string {
  if (DANGER.has(status)) return 'badge badge-danger';
  if (ACCENT.has(status)) return 'badge badge-accent';
  return 'badge';
}

/** Amount left to pay on an invoice (gross − payments − credit notes). */
export function amountDue(inv: Pick<Invoice, 'totals' | 'paid_cents' | 'credited_cents'>) {
  return Math.max(
    0,
    (inv.totals?.gross_cents ?? 0) - (inv.paid_cents ?? 0) - (inv.credited_cents ?? 0),
  );
}

/** True for an issued, unsettled invoice past its due date. */
export function isOverdue(inv: Invoice, today = isoDay(new Date())): boolean {
  return (
    inv.kind !== 'avoir' &&
    (inv.status === 'emise' || inv.status === 'partiellement_payee') &&
    Boolean(inv.due_date) &&
    (inv.due_date ?? '') < today
  );
}

/** Today in the association time zone (YYYY-MM-DD). */
export function today(): string {
  return isoDay(new Date());
}

/** Current civil year. */
export function currentYear(): number {
  return Number(today().slice(0, 4));
}
