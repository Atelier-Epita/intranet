/** Permission names used by the frontend (mirror of `pkg/catalog/permissions.go`). */
export const Permissions = {
  eventsRead: 'events.event.read',
  eventsCreate: 'events.event.create',
  eventsUpdate: 'events.event.update',
  eventsDelete: 'events.event.delete',
  eventsReadPrivate: 'events.event.read_private',
  eventsManageAll: 'events.event.manage_all',
  calendarManage: 'events.calendar.manage',
  projectsRead: 'projects.project.read',
  projectsCreate: 'projects.project.create',
  projectsReadAll: 'projects.project.read_all',
  ordersRead: 'projects.order.read',
  ordersProduce: 'projects.order.produce',
  inventoryRead: 'inventory.item.read',
  inventoryCreate: 'inventory.item.create',
  inventoryUpdate: 'inventory.item.update',
  inventoryDelete: 'inventory.item.delete',
  inventoryReadAll: 'inventory.item.read_all',
  stockAdjust: 'inventory.stock.adjust',
  maintenanceManage: 'inventory.maintenance.manage',
  issueReport: 'inventory.issue.report',
  issueHandle: 'inventory.issue.handle',
  labelPrint: 'inventory.label.print',
  locationRead: 'inventory.location.read',
  locationCreate: 'inventory.location.create',
  locationUpdate: 'inventory.location.update',
  locationDelete: 'inventory.location.delete',
  borrowingRead: 'borrowing.sheet.read',
  borrowingCreate: 'borrowing.sheet.create',
  borrowingUpdate: 'borrowing.sheet.update',
  borrowingApprove: 'borrowing.sheet.approve',
  borrowingReadAll: 'borrowing.sheet.read_all',
  identityRead: 'borrowing.identity.read',
  personManage: 'borrowing.person.manage',
  membersRead: 'members.member.read',
  membersCreate: 'members.member.create',
  membersUpdate: 'members.member.update',
  membersDelete: 'members.member.delete',
  membersReadPrivate: 'members.member.read_private',
  membersExport: 'members.member.export',
  membersForceDelete: 'members.member.force_delete',
  statusesManage: 'members.status.manage',
  trainingsManage: 'members.training.manage',
  trainingsValidate: 'members.training.validate',
  financeRead: 'finance.invoice.read',
  customerRead: 'finance.customer.read',
  customerCreate: 'finance.customer.create',
  customerUpdate: 'finance.customer.update',
  customerDelete: 'finance.customer.delete',
  supplierRead: 'finance.supplier.read',
  supplierCreate: 'finance.supplier.create',
  supplierUpdate: 'finance.supplier.update',
  supplierDelete: 'finance.supplier.delete',
  quoteRead: 'finance.quote.read',
  quoteCreate: 'finance.quote.create',
  quoteUpdate: 'finance.quote.update',
  quoteDelete: 'finance.quote.delete',
  invoiceRead: 'finance.invoice.read',
  invoiceCreate: 'finance.invoice.create',
  invoiceUpdate: 'finance.invoice.update',
  invoiceDelete: 'finance.invoice.delete',
  invoiceIssue: 'finance.invoice.issue',
  paymentRead: 'finance.payment.read',
  paymentRecord: 'finance.payment.record',
  paymentConfirm: 'finance.payment.confirm',
  purchaseRequest: 'finance.purchase.request',
  purchaseRead: 'finance.purchase.read',
  purchaseApprove: 'finance.purchase.approve',
  expenseSubmit: 'finance.expense.submit',
  expenseApprove: 'finance.expense.approve',
  budgetManage: 'finance.budget.manage',
  accountRead: 'finance.account.read',
  accountManage: 'finance.account.manage',
  exportRun: 'finance.export.run',
  devicesRead: 'devices.device.read',
  devicesCreate: 'devices.device.create',
  devicesUpdate: 'devices.device.update',
  devicesDelete: 'devices.device.delete',
  jobSubmit: 'devices.job.submit',
  deviceFileManage: 'devices.file.manage',
  rolesRead: 'authz.role.read',
  rolesCreate: 'authz.role.create',
  rolesUpdate: 'authz.role.update',
  rolesDelete: 'authz.role.delete',
  rolesAssign: 'authz.role.assign',
  apiKeysRead: 'authz.apikey.read',
  apiKeysRevoke: 'authz.apikey.revoke',
  loginsRead: 'authz.login.read',
  auditRead: 'audit.record.read',
  organizationUpdate: 'settings.organization.update',
  sitesManage: 'settings.site.manage',
  webhookManage: 'notifications.webhook.manage',
  broadcastSend: 'notifications.broadcast.send',
} as const;

export type Permission = (typeof Permissions)[keyof typeof Permissions];

/** Deny-by-default permission check against the permissions returned by `/v1/auth/me`. */
export function can(
  granted: readonly string[] | undefined | null,
  permission: string | undefined,
): boolean {
  if (!permission) return true;
  return granted?.includes(permission) ?? false;
}

/** Returns a `can(permission)` helper bound to a permission list. */
export function createCan(granted: readonly string[] | undefined | null) {
  const set = new Set(granted ?? []);
  return (permission?: string): boolean => !permission || set.has(permission);
}

/** True when `check` allows at least one of `permissions`. */
export function canAny(check: (p?: string) => boolean, permissions: readonly string[]): boolean {
  return permissions.some((p) => check(p));
}
