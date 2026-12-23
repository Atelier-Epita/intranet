import {
  Announcement02,
  Bank,
  BarChartSquare02,
  Building07,
  Calculator,
  CheckDone01,
  ClipboardCheck,
  CreditCard01,
  File06,
  FileCheck02,
  FileShield02,
  Key01,
  LayersThree01,
  MessageChatSquare,
  Package,
  Percent02,
  PieChart01,
  Receipt,
  ReceiptCheck,
  Settings01,
  ShieldTick,
  ShoppingCart01,
  Tool02,
  Truck01,
  Users01,
  UsersCheck,
} from '@untitledui/icons';
import type { TFunction } from 'i18next';
import type { FC } from 'react';
import type { HubTab } from '../components/HubLayout';
import { type AdminSection, visibleSections } from '../features/admin/sections';
import { visibleFinanceSections } from '../features/finance/access';
import { SALES_SECTIONS } from '../features/sales/access';
import type { ModuleKey } from './nav';

type Can = (permission?: string) => boolean;
/** Icon of a section and its group: a line separates the groups. */
type Look = [icon: FC<{ className?: string }>, group: number];

/** Section of a module in its sidebar panel. */
export interface SubmenuTab extends HubTab {
  icon: Look[0];
  group: number;
}

const FINANCE: Record<ReturnType<typeof visibleFinanceSections>[number]['key'], Look> = {
  dashboard: [BarChartSquare02, 0],
  customers: [Users01, 1],
  suppliers: [Truck01, 1],
  quotes: [File06, 2],
  invoices: [ReceiptCheck, 2],
  payments: [CreditCard01, 2],
  purchases: [ShoppingCart01, 3],
  expenses: [Receipt, 3],
  budgets: [PieChart01, 3],
  accounting: [Calculator, 4],
  bank: [Bank, 4],
  settings: [Settings01, 4],
};

const SALES: Record<(typeof SALES_SECTIONS)[number]['key'], Look> = {
  orders: [ClipboardCheck, 0],
  production: [Tool02, 0],
  dashboard: [BarChartSquare02, 0],
  products: [Package, 1],
  categories: [LayersThree01, 1],
  promotions: [Percent02, 1],
};

const ADMIN: Record<AdminSection['key'], Look> = {
  roles: [ShieldTick, 0],
  assignments: [UsersCheck, 0],
  apiKeys: [Key01, 0],
  organization: [Building07, 1],
  statuses: [CheckDone01, 1],
  trainingTypes: [ClipboardCheck, 1],
  documents: [FileCheck02, 1],
  audit: [FileShield02, 2],
  notifications: [Announcement02, 2],
  discord: [MessageChatSquare, 2],
};

const tab = (to: string, label: string, exact: boolean, [icon, group]: Look): SubmenuTab => ({
  to,
  label,
  exact,
  icon,
  group,
});

/** Sections of a module the user may open, shown beside its sidebar entry; empty without a submenu. */
export function submenuOf(key: ModuleKey, can: Can, t: TFunction): SubmenuTab[] {
  switch (key) {
    case 'finance':
      return visibleFinanceSections(can).map((s) =>
        tab(s.to, t(`finance.sections.${s.key}`), s.key === 'dashboard', FINANCE[s.key]),
      );
    case 'sales':
      return SALES_SECTIONS.filter((s) => can(s.permission)).map((s) =>
        tab(s.to, t(`sales.sections.${s.key}`), true, SALES[s.key]),
      );
    case 'admin':
      return visibleSections(can).map((s) =>
        tab(s.to, t(`admin.sections.${s.key}`), false, ADMIN[s.key]),
      );
    default:
      return [];
  }
}
