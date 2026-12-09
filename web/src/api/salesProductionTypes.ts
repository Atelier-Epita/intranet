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
