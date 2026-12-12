import { type Download, download, pageQuery, request } from './client';
import { FINANCE_BASE as BASE, listPage } from './finance';
import type {
  Allocation,
  Budget,
  BudgetInput,
  CategoryInput,
  Expense,
  ExpenseInput,
  FinanceCategory,
  JournalEntry,
  ListFilters,
  MatchStatus,
  MatchTransaction,
  Payment,
  PaymentInput,
  Purchase,
  PurchaseInput,
  ReceiveLine,
} from './financeOpsTypes';
import type { Page, PageParams } from './types';

const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

// Payments and bank reconciliation.

export function listPayments(
  filters: { site: string; document?: string } & PageParams,
  signal?: Signal,
) {
  return listPage<Payment>('/payments', filters, signal);
}

export function recordPayment(input: PaymentInput): Promise<Payment> {
  return request(`${BASE}/payments`, { method: 'POST', body: input });
}

export function listMatchTransactions(
  filters: { site: string; status?: MatchStatus; review?: 'pending' } & PageParams,
  signal?: Signal,
) {
  return listPage<MatchTransaction>('/bank-transactions', filters, signal);
}

/** Records the payment of a transaction (best suggestion when no allocation is given). */
export function confirmMatch(
  id: string,
  input: { allocations?: Allocation[]; method?: string } = {},
): Promise<Payment> {
  return request(`${BASE}/bank-transactions/${enc(id)}/confirm`, { method: 'POST', body: input });
}

export function ignoreMatch(id: string): Promise<void> {
  return request(`${BASE}/bank-transactions/${enc(id)}/ignore`, { method: 'POST' });
}

/** Recomputes the categories and suggestions of one page of the unreviewed history. */
export function reclassifyPage(site: string, cursor?: string): Promise<Page<{ id: string }>> {
  return request(`${BASE}/bank-transactions/reclassify`, {
    method: 'POST',
    query: { site, ...pageQuery({ limit: 100, cursor }) },
  });
}

export function listCategories(site: string, signal?: Signal) {
  return request<{ items: FinanceCategory[] }>(`${BASE}/categories`, { query: { site }, signal });
}

export function createCategory(site: string, input: CategoryInput): Promise<FinanceCategory> {
  return request(`${BASE}/categories`, { method: 'POST', query: { site }, body: input });
}

/** Records the reviewed category of a transaction (replaces the provisional one). */
export function setMatchCategory(id: string, category: string): Promise<void> {
  return request(`${BASE}/bank-transactions/${enc(id)}/category`, {
    method: 'PUT',
    body: { category },
  });
}

// Purchases.

export function listPurchases(filters: ListFilters & PageParams, signal?: Signal) {
  const query = { ...filters, mine: filters.mine || undefined };
  return listPage<Purchase>('/purchases', query, signal);
}

export function getPurchase(id: string, signal?: Signal): Promise<Purchase> {
  return request(`${BASE}/purchases/${enc(id)}`, { signal });
}

export function requestPurchase(input: PurchaseInput): Promise<Purchase> {
  return request(`${BASE}/purchases`, { method: 'POST', body: input });
}

export function updatePurchase(id: string, input: PurchaseInput): Promise<Purchase> {
  return request(`${BASE}/purchases/${enc(id)}`, { method: 'PATCH', body: input });
}

export type PurchaseAction = 'approve' | 'refuse' | 'order' | 'cancel';

/** Workflow action on a purchase; approve / refuse take an optional comment. */
export function movePurchase(id: string, action: PurchaseAction, comment?: string) {
  const body = action === 'approve' || action === 'refuse' ? { comment } : undefined;
  return request<Purchase>(`${BASE}/purchases/${enc(id)}/${action}`, { method: 'POST', body });
}

/** Records a delivery; without lines everything still awaited is received. */
export function receivePurchase(id: string, lines?: ReceiveLine[]): Promise<Purchase> {
  const body = lines && lines.length > 0 ? { lines } : undefined;
  return request(`${BASE}/purchases/${enc(id)}/receive`, { method: 'POST', body });
}

export function attachPurchaseInvoice(
  id: string,
  input: { file_id?: string; reference: string; date: string },
): Promise<Purchase> {
  return request(`${BASE}/purchases/${enc(id)}/invoice`, { method: 'POST', body: input });
}

// Expense claims.

export function listExpenses(filters: ListFilters & PageParams, signal?: Signal) {
  const query = { ...filters, mine: filters.mine || undefined };
  return listPage<Expense>('/expenses', query, signal);
}

export function getExpense(id: string, signal?: Signal): Promise<Expense> {
  return request(`${BASE}/expenses/${enc(id)}`, { signal });
}

export function createExpense(input: ExpenseInput): Promise<Expense> {
  return request(`${BASE}/expenses`, { method: 'POST', body: input });
}

export function updateExpense(id: string, input: ExpenseInput): Promise<Expense> {
  return request(`${BASE}/expenses/${enc(id)}`, { method: 'PATCH', body: input });
}

export function deleteExpense(id: string): Promise<void> {
  return request(`${BASE}/expenses/${enc(id)}`, { method: 'DELETE' });
}

export type ExpenseAction = 'submit' | 'approve' | 'refuse';

export function moveExpense(id: string, action: ExpenseAction, comment?: string) {
  const body = action === 'submit' ? undefined : { comment };
  return request<Expense>(`${BASE}/expenses/${enc(id)}/${action}`, { method: 'POST', body });
}

// Dashboard.

/** Dashboard figures; sections the caller may not see are absent. */
export interface FinanceSummary {
  unpaid?: { total_cents: number; count: number; overdue_count: number };
  approvals?: { purchases?: number; expenses?: number };
  budgets?: { fiscal_year: number; items: Budget[] };
}

export function getFinanceSummary(
  filters: { site?: string; top?: number },
  signal?: Signal,
): Promise<FinanceSummary> {
  return request(`${BASE}/summary`, { query: filters, signal });
}

/** Dashboard chart series; series the caller may not see are absent. */
export interface FinanceCharts {
  cashflow?: { month: string; in_cents: number; out_cents: number }[];
  aging?: {
    key: 'not_due' | 'late_30' | 'late_60' | 'late_60_plus';
    total_cents: number;
    count: number;
  }[];
  spending?: { category: string; total_cents: number }[];
}

export function getFinanceCharts(
  filters: { site?: string; months?: number },
  signal?: Signal,
): Promise<FinanceCharts> {
  return request(`${BASE}/summary/charts`, { query: filters, signal });
}

// Budgets.

export function listBudgets(
  filters: { site?: string; project?: string; year?: number } & PageParams,
  signal?: Signal,
) {
  return listPage<Budget>('/budgets', filters, signal);
}

export function createBudget(input: BudgetInput): Promise<Budget> {
  return request(`${BASE}/budgets`, { method: 'POST', body: input });
}

export function updateBudget(id: string, input: BudgetInput): Promise<Budget> {
  return request(`${BASE}/budgets/${enc(id)}`, { method: 'PATCH', body: input });
}

export function deleteBudget(id: string): Promise<void> {
  return request(`${BASE}/budgets/${enc(id)}`, { method: 'DELETE' });
}

// Accounting.

export function listJournal(
  filters: { site: string; year: number; journal?: string } & PageParams,
  signal?: Signal,
) {
  return listPage<JournalEntry>('/journal', filters, signal);
}

/** FEC export of a site and fiscal year (sensitive, audited). */
export function exportFec(site: string, year: number): Promise<Download> {
  return download(`${BASE}/exports/fec`, `FEC-${site}-${year}.txt`, {
    query: { site, year },
    cache: 'no-store',
  });
}
