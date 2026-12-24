/** Finance API types: payments, purchases, expenses, budgets, accounting and settings. */
import type { Capabilities, Line, Totals } from './financeTypes';

export const PAYMENT_METHODS = [
  'transfer',
  'cheque',
  'cash',
  'card',
  'sumup',
  'direct_debit',
  'other',
] as const;
export type PaymentMethod = (typeof PAYMENT_METHODS)[number];
export type AllocationKind = 'invoice' | 'purchase' | 'expense';

export interface Allocation {
  kind: AllocationKind;
  id: string;
  amount_cents: number;
}

export interface PaymentInput {
  site_id: string;
  date: string;
  method: PaymentMethod;
  incoming?: boolean;
  amount_cents: number;
  fees_cents?: number;
  reference?: string;
  bank_transaction_id?: string;
  allocations: Allocation[];
}

export interface Payment extends PaymentInput {
  id: string;
  created_by?: string;
  created_at: string;
}

export const MATCH_STATUSES = ['new', 'suggested', 'matched', 'ignored'] as const;
export type MatchStatus = (typeof MATCH_STATUSES)[number];

export interface MatchSuggestion {
  kind: AllocationKind;
  id: string;
  reference?: string;
  amount_cents: number;
  score: number;
  reason?: string;
}

export const CATEGORY_DIRECTIONS = ['debit', 'credit', 'both'] as const;
export type CategoryDirection = (typeof CATEGORY_DIRECTIONS)[number];

/** Transaction category: system ones are seeded, the others are created by treasurers. */
export interface FinanceCategory {
  id: string;
  group: string;
  name: string;
  direction: CategoryDirection;
  system: boolean;
}

export interface CategoryInput {
  group: string;
  name: string;
  direction: CategoryDirection;
}

export interface CategorySuggestion {
  id: string;
  score: number;
  reason?: string;
}

export interface MatchTransaction {
  id: string;
  account_id: string;
  site_id: string;
  amount_cents: number;
  currency: string;
  booking_date: string;
  counterparty?: string;
  remittance?: string;
  status: MatchStatus;
  suggestions?: MatchSuggestion[];
  /** Effective category: the most probable one until `category_reviewed`. */
  category?: string;
  category_suggestions?: CategorySuggestion[];
  category_reviewed?: boolean;
  payment_id?: string;
}

export const PURCHASE_STATUSES = [
  'requested',
  'approved',
  'rejected',
  'ordered',
  'partially_received',
  'received',
  'invoiced',
  'paid',
  'cancelled',
] as const;
export type PurchaseStatus = (typeof PURCHASE_STATUSES)[number];

export interface PurchaseLine extends Line {
  id?: string;
  item_id?: string;
  /** Quantity received so far (milli-units). */
  received_milli?: number;
}

/** Quantity received on a purchase line (milli-units). */
export interface ReceiveLine {
  line_id: string;
  quantity_milli: number;
}

/** One delivery of a purchase. */
export interface PurchaseReceipt {
  seq: number;
  received_by: string;
  received_at: string;
  lines: ReceiveLine[];
}

export interface PurchaseInput {
  site_id: string;
  project_id?: string;
  budget_id?: string;
  supplier_id?: string;
  title: string;
  justification?: string;
  account?: string;
  lines: PurchaseLine[];
}

export interface Purchase extends PurchaseInput {
  capabilities?: Capabilities;
  id: string;
  version: number;
  status: PurchaseStatus;
  totals?: Totals;
  requested_by: string;
  approved_by?: string;
  decision_comment?: string;
  supplier_invoice_file_id?: string;
  supplier_invoice_ref?: string;
  supplier_invoice_date?: string;
  paid_cents?: number;
  receipts?: PurchaseReceipt[];
  created_at: string;
  updated_at?: string;
  approved_at?: string;
  ordered_at?: string;
  received_at?: string;
}

export const EXPENSE_STATUSES = [
  'draft',
  'submitted',
  'approved',
  'rejected',
  'reimbursed',
] as const;
export type ExpenseStatus = (typeof EXPENSE_STATUSES)[number];
export const EXPENSE_CATEGORIES = [
  'supplies',
  'equipment',
  'travel',
  'meals',
  'accommodation',
  'other',
] as const;
export type ExpenseCategory = (typeof EXPENSE_CATEGORIES)[number];

export interface ExpenseInput {
  site_id: string;
  project_id?: string;
  budget_id?: string;
  title: string;
  date: string;
  category: ExpenseCategory;
  amount_cents: number;
  vat_cents?: number;
  receipt_file_ids?: string[];
}

export interface Expense extends ExpenseInput {
  capabilities?: Capabilities;
  id: string;
  version: number;
  requester_id: string;
  status: ExpenseStatus;
  approved_by?: string;
  decision_comment?: string;
  paid_cents?: number;
  created_at: string;
  submitted_at?: string;
  decided_at?: string;
}

export interface ListFilters {
  site?: string;
  project?: string;
  status?: string;
  budget?: string;
  mine?: boolean;
  /** Purchases only: title, supplier invoice reference, supplier name. */
  q?: string;
}

export interface BudgetInput {
  site_id: string;
  project_id?: string;
  name: string;
  fiscal_year: number;
  amount_cents?: number;
  notes?: string;
}

export interface Budget extends BudgetInput {
  capabilities?: Capabilities;
  id: string;
  version: number;
  consumption?: {
    committed_cents?: number;
    paid_cents?: number;
    revenue_cents?: number;
    remaining_cents?: number;
  };
}

export interface JournalLine {
  account: string;
  account_label?: string;
  aux_account?: string;
  aux_label?: string;
  label?: string;
  debit_cents: number;
  credit_cents: number;
}

export interface JournalEntry {
  id: string;
  site_id: string;
  fiscal_year: number;
  journal: string;
  journal_label?: string;
  number: number;
  date: string;
  piece_ref?: string;
  label?: string;
  source?: { kind: string; id: string };
  lines: JournalLine[];
}

export const ACCOUNT_KEYS = [
  'customers',
  'suppliers',
  'members',
  'bank',
  'sales',
  'purchases',
  'bank_fees',
  'vat_collected',
  'vat_deductible',
] as const;
export const JOURNAL_KEYS = ['sales', 'purchases', 'bank', 'misc'] as const;

export interface FinanceSettings {
  vat_number?: string;
  electronic_address?: string;
  late_penalty?: string;
  payment_terms_days?: number;
  iban?: string;
  bic?: string;
  vat_on_debits?: boolean;
  fiscal_year_start_month?: number;
  accounts?: Partial<Record<(typeof ACCOUNT_KEYS)[number], string>> & {
    expenses?: Record<string, string>;
  };
  journals?: Partial<Record<(typeof JOURNAL_KEYS)[number], string>>;
  updated_at?: string;
}
