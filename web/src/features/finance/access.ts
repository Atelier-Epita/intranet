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
  { key: 'dashboard', to: '/app/finances', visible: any(...FINANCE_PERMISSIONS) },
  { key: 'customers', to: '/app/finances/clients', visible: any(P.customerRead) },
  { key: 'suppliers', to: '/app/finances/fournisseurs', visible: any(P.supplierRead) },
  { key: 'quotes', to: '/app/finances/devis', visible: any(P.quoteRead, P.quoteCreate) },
  { key: 'invoices', to: '/app/finances/factures', visible: any(P.invoiceRead) },
  { key: 'payments', to: '/app/finances/paiements', visible: (can) => paymentAccess(can).read },
  {
    key: 'purchases',
    to: '/app/finances/achats',
    visible: any(P.purchaseRead, P.purchaseRequest, P.purchaseApprove),
  },
  {
    key: 'expenses',
    to: '/app/finances/notes-de-frais',
    visible: any(P.expenseSubmit, P.expenseApprove),
  },
  { key: 'budgets', to: '/app/finances/budgets', visible: any(P.budgetManage, P.purchaseRead) },
  { key: 'accounting', to: '/app/finances/comptabilite', visible: any(P.exportRun) },
  { key: 'bank', to: '/app/finances/banque', visible: any(P.accountRead, P.accountManage) },
  { key: 'settings', to: '/app/finances/parametres', visible: any(P.organizationUpdate) },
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
