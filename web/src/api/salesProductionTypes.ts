export const ITEM_STATUSES = ['todo', 'in_progress', 'done', 'failed', 'cancelled'] as const;
export type ItemStatus = (typeof ITEM_STATUSES)[number];

export const TASK_STATUSES = ['todo', 'in_progress', 'done', 'skipped'] as const;
export type TaskStatus = (typeof TASK_STATUSES)[number] | 'failed';

export interface ProductionTask {
  id: string;
  version: number;
  order_id: string;
  site_id: string;
  project_id: string;
  item_id?: string;
  line_id?: string;
  product_id?: string;
  name: string;
  mode: 'per_order' | 'per_unit';
  position: number;
  status: TaskStatus;
  assignee_id?: string;
  asset_ids: string[];
  text?: string;
  started_at?: string;
  done_at?: string;
}

export interface ProductionItem {
  id: string;
  version: number;
  order_id: string;
  site_id: string;
  project_id: string;
  line_id?: string;
  product_id?: string;
  sku?: string;
  kind: 'unit' | 'group';
  name: string;
  code: string;
  parent_id?: string;
  /** Rank of the unit among the units of its line (1-based) and their number. */
  index?: number;
  count?: number;
  attributes: Record<string, string>;
  notes?: string;
  status: ItemStatus;
  replaces_id?: string;
  failure_reason?: string;
  asset_ids?: string[];
  tasks: ProductionTask[];
  children?: ProductionItem[];
  /** What the caller may do on this item (update, update_task, report_failure, print). */
  capabilities: Record<string, boolean>;
  created_at: string;
  updated_at: string;
}

export interface ProductionEvent {
  id: string;
  order_id: string;
  item_id?: string;
  task_id?: string;
  actor: string;
  action: string;
  detail?: Record<string, string>;
  at: string;
}

export interface ProductionProgress {
  items: number;
  done: number;
  percent: number;
  tasks_total: number;
  tasks: Record<string, number>;
}

export interface ItemFilters {
  order?: string;
  project?: string;
  status?: string;
  roots?: boolean;
}

export interface SyncResult {
  created: number;
  tasks: number;
  cancelled: number;
  kept: number;
}

export interface PrintInput {
  item_ids?: string[];
  template: string;
  copies: number;
  printer_id?: string;
}

export interface FailureInput {
  reason: string;
  task_id?: string;
  replace?: boolean;
  rebuy?: boolean;
}

export interface Failure {
  item: ProductionItem;
  replacement?: ProductionItem;
  need_id?: string;
  need_failed?: boolean;
}

export type DesignScope = 'order' | 'line' | 'items';

export interface Design {
  id: string;
  version: number;
  order_id: string;
  asset_id: string;
  scope: DesignScope;
  line_id?: string;
  item_ids?: string[];
  created_at: string;
  updated_at: string;
}

export interface DesignInput {
  asset_id?: string;
  scope?: DesignScope;
  line_id?: string;
  item_ids?: string[];
  mapping?: { code: string; asset_id: string }[];
}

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
  number: string;
  subject?: string;
  status: string;
  delivery_date?: string;
  late: boolean;
  blocked: number;
  items: number;
  done: number;
  percent: number;
  failed_units: number;
  rework_bp: number;
  revenue_cents: number;
  margin_cents: number;
  margin_bp: number;
}

export interface DashboardLoad {
  assignee?: string;
  todo: number;
  in_progress: number;
}

export interface Dashboard {
  orders: Record<string, number>;
  progress: ProductionProgress;
  late: number;
  blocked: number;
  failed_units: number;
  units: number;
  rework_bp: number;
  rows: DashboardRow[];
  workload: DashboardLoad[];
  activity: ProductionEvent[];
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
