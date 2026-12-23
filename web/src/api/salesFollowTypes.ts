/** Follow-up of an order in the sales service: purchases, margin, trace, stock and dashboard. */
import type { ItemStatus } from './projectProductionTypes';
import type { OrderStatus } from './salesTypes';

export interface PurchaseLink {
  id: string;
  order_id: string;
  line_id?: string;
  item_id?: string;
  kind: 'purchase' | 'need';
  ref_id: string;
  title?: string;
  status?: string;
  amount_cents: number;
  note?: string;
  created_at: string;
}

export interface PurchaseLinkInput {
  kind: 'purchase' | 'need';
  ref_id: string;
  line_id?: string;
  item_id?: string;
  note?: string;
}

export interface OrderMargin {
  revenue_cents: number;
  purchases_cents: number;
  margin_cents: number;
  margin_bp: number;
  units: number;
  failed_units: number;
  rework_bp: number;
  links: number;
  pending: number;
}

export interface OrderTrace {
  order_id: string;
  /** The caller may not read the items of the project. */
  items_hidden?: boolean;
  documents: { id: string; kind: string; number?: string; status: string }[];
  lines: {
    line_id: string;
    description: string;
    net_cents: number;
    failed: number;
    items: {
      id: string;
      code: string;
      status: ItemStatus;
      replaces_id?: string;
      failure_reason?: string;
    }[];
    purchases: PurchaseLink[];
  }[];
  unassigned: PurchaseLink[];
}

export interface DashboardRow {
  order_id: string;
  project_id?: string;
  number: string;
  subject?: string;
  status: OrderStatus;
  delivery_date?: string;
  late: boolean;
  items: number;
  done: number;
  percent: number;
  waiting: number;
  in_progress: number;
  failed_units: number;
  rework_bp: number;
  revenue_cents: number;
  margin_cents: number;
  margin_bp: number;
}

/** Production of the running orders, from the summaries of their projects. */
export interface DashboardProgress {
  items: number;
  done: number;
  percent: number;
  waiting: number;
  in_progress: number;
  failed_units: number;
}

export interface Dashboard {
  orders: Record<string, number>;
  progress: DashboardProgress;
  late: number;
  waiting: number;
  failed_units: number;
  units: number;
  rework_bp: number;
  rows: DashboardRow[];
}

export type StockStatus = 'reserved' | 'short' | 'consumed' | 'released' | 'failed';

export interface StockReservation {
  id: string;
  order_id: string;
  line_id: string;
  item_id: string;
  quantity: number;
  held: number;
  missing: number;
  status: StockStatus;
  need_id?: string;
  error?: string;
  created_at: string;
  updated_at: string;
}

export interface StockView {
  items: StockReservation[];
  summary: { lines: number; held: number; missing: number; failed: number };
}
