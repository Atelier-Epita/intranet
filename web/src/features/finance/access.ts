import { Permissions as P, type Permission } from '../../lib/permissions';

type Can = (permission?: string) => boolean;

/** Every finance permission: holding any of them shows the Finances module. */
export const FINANCE_PERMISSIONS: readonly Permission[] = [
  P.customerRead,
  P.customerCreate,
  P.customerUpdate,
  P.customerDelete,
  P.supplierRead,
  P.supplierCreate,
  P.supplierUpdate,
  P.supplierDelete,
  P.quoteRead,
  P.quoteCreate,
  P.quoteUpdate,
  P.quoteDelete,
  P.invoiceRead,
  P.invoiceCreate,
  P.invoiceUpdate,
  P.invoiceDelete,
  P.invoiceIssue,
  P.paymentRead,
  P.paymentRecord,
  P.paymentConfirm,
  P.purchaseRequest,
  P.purchaseRead,
  P.purchaseApprove,
  P.expenseSubmit,
  P.expenseApprove,
  P.budgetManage,
  P.accountRead,
  P.accountManage,
  P.exportRun,
];

/**
 * Payment rights. The dedicated payment permissions replace `finance.invoice.read` (read) and
 * `finance.invoice.issue` (record, confirm); the old names are still accepted as a fallback.
 */
export function paymentAccess(can: Can) {
  return {
    read: can(P.paymentRead) || can(P.invoiceRead),
    record: can(P.paymentRecord) || can(P.invoiceIssue),
    confirm: can(P.paymentConfirm) || can(P.invoiceIssue),
  };
}

export type FinanceSectionKey =
  | 'dashboard'
  | 'customers'
  | 'suppliers'
  | 'quotes'
  | 'invoices'
  | 'payments'
  | 'purchases'
  | 'expenses'
  | 'budgets'
  | 'accounting'
  | 'bank'
  | 'settings';

export interface FinanceSection {
  key: FinanceSectionKey;
  to: string;
  visible: (can: Can) => boolean;
}

const any =
  (...perms: Permission[]) =>
  (can: Can) =>
    perms.some((p) => can(p));

/** Sub-navigation of the finance hub. */
export const FINANCE_SECTIONS: readonly FinanceSection[] = [
  { key: 'dashboard', to: '/app/finance', visible: any(...FINANCE_PERMISSIONS) },
  { key: 'customers', to: '/app/finance/customers', visible: any(P.customerRead) },
  { key: 'suppliers', to: '/app/finance/suppliers', visible: any(P.supplierRead) },
  { key: 'quotes', to: '/app/finance/quotes', visible: any(P.quoteRead, P.quoteCreate) },
  { key: 'invoices', to: '/app/finance/invoices', visible: any(P.invoiceRead) },
  { key: 'payments', to: '/app/finance/payments', visible: (can) => paymentAccess(can).read },
  {
    key: 'purchases',
    to: '/app/finance/purchases',
    visible: any(P.purchaseRead, P.purchaseRequest, P.purchaseApprove),
  },
  {
    key: 'expenses',
    to: '/app/finance/expenses',
    visible: any(P.expenseSubmit, P.expenseApprove),
  },
  { key: 'budgets', to: '/app/finance/budgets', visible: any(P.budgetManage, P.purchaseRead) },
  { key: 'accounting', to: '/app/finance/accounting', visible: any(P.exportRun) },
  { key: 'bank', to: '/app/finance/bank', visible: any(P.accountRead, P.accountManage) },
  { key: 'settings', to: '/app/finance/settings', visible: any(P.organizationUpdate) },
];

export function visibleFinanceSections(can: Can): FinanceSection[] {
  return FINANCE_SECTIONS.filter((s) => s.visible(can));
}

/**
 * Whether the caller may perform action on doc: the server capabilities when present, otherwise
 * the permission-based fallback (older responses).
 */
export function capable(
  doc: { capabilities?: Partial<Record<string, boolean>> },
  action: string,
  fallback: boolean,
): boolean {
  return doc.capabilities ? doc.capabilities[action] === true : fallback;
}

/** Project treasury tab: quotes, invoices or purchases readable by the caller. */
export function canSeeTreasury(can: Can): boolean {
  return [P.quoteRead, P.invoiceRead, P.purchaseRead, P.purchaseRequest].some((p) => can(p));
}

/** Rights on customers and suppliers. */
export const PARTY_PERMS = {
  customers: {
    create: P.customerCreate,
    update: P.customerUpdate,
    delete: P.customerDelete,
  },
  suppliers: {
    create: P.supplierCreate,
    update: P.supplierUpdate,
    delete: P.supplierDelete,
  },
} as const;
