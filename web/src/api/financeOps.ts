import { download, enc, http, listPage, request, type Signal } from './client';
import { FINANCE_BASE as BASE } from './finance';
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

// Payments and bank reconciliation.

export const listPayments = (
  filters: { site: string; document?: string } & PageParams,
  signal?: Signal,
) => listPage<Payment>(`${BASE}/payments`, filters, signal);

export const recordPayment = (input: PaymentInput) => http.post<Payment>(`${BASE}/payments`, input);

export const listMatchTransactions = (
  filters: { site: string; status?: MatchStatus; review?: 'pending' } & PageParams,
  signal?: Signal,
) => listPage<MatchTransaction>(`${BASE}/bank-transactions`, filters, signal);

/** Records the payment of a transaction (best suggestion when no allocation is given). */
export const confirmMatch = (
  id: string,
  input: { allocations?: Allocation[]; method?: string } = {},
) => http.post<Payment>(`${BASE}/bank-transactions/${enc(id)}/confirm`, input);

export const ignoreMatch = (id: string) =>
  http.post<void>(`${BASE}/bank-transactions/${enc(id)}/ignore`);

/** Recomputes the categories and suggestions of one page of the unreviewed history. */
export const reclassifyPage = (site: string, cursor?: string) =>
  http.post<Page<{ id: string }>>(`${BASE}/bank-transactions/reclassify`, undefined, {
    site,
    limit: 100,
    cursor,
  });

export const listCategories = (site: string, signal?: Signal) =>
  request<{ items: FinanceCategory[] }>(`${BASE}/categories`, { query: { site }, signal });

export const createCategory = (site: string, input: CategoryInput) =>
  http.post<FinanceCategory>(`${BASE}/categories`, input, { site });

/** Records the reviewed category of a transaction (replaces the provisional one). */
export const setMatchCategory = (id: string, category: string) =>
  http.put<void>(`${BASE}/bank-transactions/${enc(id)}/category`, { category });

// Purchases.

export const listPurchases = (filters: ListFilters & PageParams, signal?: Signal) =>
  listPage<Purchase>(`${BASE}/purchases`, { ...filters, mine: filters.mine || undefined }, signal);

export const getPurchase = (id: string, signal?: Signal) =>
  http.get<Purchase>(`${BASE}/purchases/${enc(id)}`, signal);

export const requestPurchase = (input: PurchaseInput) =>
  http.post<Purchase>(`${BASE}/purchases`, input);

export const updatePurchase = (id: string, input: PurchaseInput) =>
  http.patch<Purchase>(`${BASE}/purchases/${enc(id)}`, input);

export type PurchaseAction = 'approve' | 'refuse' | 'order' | 'cancel';

/** Approval or refusal of the version the caller saw: a document changed since is refused (409). */
export interface Decision {
  version: number;
  comment?: string;
}

/** Workflow action on a purchase; approve / refuse need the decision. */
export const movePurchase = (id: string, action: PurchaseAction, decision?: Decision) =>
  http.post<Purchase>(
    `${BASE}/purchases/${enc(id)}/${action}`,
    action === 'approve' || action === 'refuse' ? decision : undefined,
  );

/** Records a delivery; without lines everything still awaited is received. */
export const receivePurchase = (id: string, lines?: ReceiveLine[]) =>
  http.post<Purchase>(
    `${BASE}/purchases/${enc(id)}/receive`,
    lines?.length ? { lines } : undefined,
  );

export const attachPurchaseInvoice = (
  id: string,
  input: { file_id?: string; reference: string; date: string },
) => http.post<Purchase>(`${BASE}/purchases/${enc(id)}/invoice`, input);

// Expense claims.

export const listExpenses = (filters: ListFilters & PageParams, signal?: Signal) =>
  listPage<Expense>(`${BASE}/expenses`, { ...filters, mine: filters.mine || undefined }, signal);

export const getExpense = (id: string, signal?: Signal) =>
  http.get<Expense>(`${BASE}/expenses/${enc(id)}`, signal);

export const createExpense = (input: ExpenseInput) => http.post<Expense>(`${BASE}/expenses`, input);

export const updateExpense = (id: string, input: ExpenseInput) =>
  http.patch<Expense>(`${BASE}/expenses/${enc(id)}`, input);

export const deleteExpense = (id: string) => http.delete(`${BASE}/expenses/${enc(id)}`);

export type ExpenseAction = 'submit' | 'approve' | 'refuse';

export const moveExpense = (id: string, action: ExpenseAction, decision?: Decision) =>
  http.post<Expense>(
    `${BASE}/expenses/${enc(id)}/${action}`,
    action === 'submit' ? undefined : decision,
  );

// Dashboard.

/** Dashboard figures; sections the caller may not see are absent. */
export interface FinanceSummary {
  unpaid?: { total_cents: number; count: number; overdue_count: number };
  approvals?: { purchases?: number; expenses?: number };
  budgets?: { fiscal_year: number; items: Budget[] };
}

export const getFinanceSummary = (filters: { site?: string; top?: number }, signal?: Signal) =>
  request<FinanceSummary>(`${BASE}/summary`, { query: filters, signal });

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

export const getFinanceCharts = (filters: { site?: string; months?: number }, signal?: Signal) =>
  request<FinanceCharts>(`${BASE}/summary/charts`, { query: filters, signal });

// Budgets.

export const listBudgets = (
  filters: { site?: string; project?: string; year?: number } & PageParams,
  signal?: Signal,
) => listPage<Budget>(`${BASE}/budgets`, filters, signal);

export const createBudget = (input: BudgetInput) => http.post<Budget>(`${BASE}/budgets`, input);

export const updateBudget = (id: string, input: BudgetInput) =>
  http.patch<Budget>(`${BASE}/budgets/${enc(id)}`, input);

export const deleteBudget = (id: string) => http.delete(`${BASE}/budgets/${enc(id)}`);

// Accounting.

export const listJournal = (
  filters: { site: string; year: number; journal?: string } & PageParams,
  signal?: Signal,
) => listPage<JournalEntry>(`${BASE}/journal`, filters, signal);

/** State of a fiscal year: a closed one takes no more entries. */
export interface JournalClosing {
  fiscal_year: number;
  end_date: string;
  closable: boolean;
  closed_at?: string;
  closed_by?: string;
}

export const getJournalClosing = (site: string, year: number, signal?: Signal) =>
  http.get<JournalClosing>(`${BASE}/journal/closing?site=${enc(site)}&year=${year}`, signal);

/** Closes a fiscal year that has ended, for good (sensitive). */
export const closeFiscalYear = (site: string, year: number) =>
  http.post<JournalClosing>(`${BASE}/journal/closing`, undefined, { site, year });

/** FEC export of a site and fiscal year (sensitive, audited). */
export const exportFec = (site: string, year: number) =>
  download(`${BASE}/exports/fec`, `FEC-${site}-${year}.txt`, {
    query: { site, year },
    cache: 'no-store',
  });
