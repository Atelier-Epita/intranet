/** Production of a project (`services/projects/openapi.yaml`): the source of truth of completion. */
import type { Personalization } from './personalizationTypes';
import type { OrderStatus, PlanLine, Sourcing } from './salesTypes';

export const ITEM_STATUSES = [
  'todo',
  'waiting',
  'in_progress',
  'done',
  'failed',
  'cancelled',
] as const;
export type ItemStatus = (typeof ITEM_STATUSES)[number];

export const WAITING_REASONS = ['delivery', 'customer', 'other'] as const;
export type WaitingReason = (typeof WAITING_REASONS)[number];

export const ITEM_KINDS = ['unit', 'group', 'option'] as const;
export type ItemKind = (typeof ITEM_KINDS)[number];

export const TASK_STATUSES = ['todo', 'in_progress', 'done', 'skipped'] as const;
export type TaskStatus = (typeof TASK_STATUSES)[number] | 'failed';

export interface ProductionTask {
  id: string;
  version: number;
  order_id?: string;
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

/** One thing to complete: a unit, an option applied to an item, or a group of units. */
export interface ProductionItem {
  id: string;
  version: number;
  order_id?: string;
  site_id: string;
  project_id: string;
  line_id?: string;
  product_id?: string;
  sku?: string;
  kind: ItemKind;
  name: string;
  code: string;
  /** Group holding the item. */
  parent_id?: string;
  /** Item the option is applied to. */
  host_id?: string;
  /** Unit at the top of the hosts of an option. */
  unit_id?: string;
  option_name?: string;
  sourcing?: Sourcing;
  personalization?: Personalization[];
  /** Rank of the unit among the units of its line (1-based) and their number. */
  index?: number;
  count?: number;
  attributes: Record<string, string>;
  notes?: string;
  /** Status of the item alone. */
  status: ItemStatus;
  /** Status with its options: done only when all of them are. */
  overall?: ItemStatus;
  waiting_reason?: WaitingReason;
  waiting_note?: string;
  replaces_id?: string;
  failure_reason?: string;
  /** Kept because work was done on it, although the order no longer asks for it. */
  surplus?: boolean;
  asset_ids?: string[];
  tasks: ProductionTask[];
  /** Options applied to the item, nested. */
  options?: ProductionItem[];
  /** Members of a group. */
  children?: ProductionItem[];
  /** What the caller may do on this item (update, update_task, report_failure, print). */
  capabilities: Record<string, boolean>;
  created_at: string;
  updated_at: string;
}

export interface ProductionEvent {
  id: string;
  order_id?: string;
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
  units: number;
  units_done: number;
  tasks_total: number;
  tasks: Record<string, number>;
  statuses: Partial<Record<ItemStatus, number>>;
}

/** Items of a line by status. */
export interface LineCounts {
  total: number;
  todo: number;
  waiting: number;
  in_progress: number;
  done: number;
  failed: number;
}

export interface ProductionLine extends PlanLine {
  counts: LineCounts;
}

export interface ProductionLoad {
  assignee?: string;
  todo: number;
  in_progress: number;
}

/** Production dashboard of a project. */
export interface ProjectProduction {
  /** Order produced by the project, if any. */
  order?: {
    id: string;
    number: string;
    status: OrderStatus;
    revision: number;
    delivery_date?: string;
  };
  /** Revision of the order the items were made from. */
  synced_revision?: number;
  /** The order changed since the last synchronisation. */
  outdated: boolean;
  /** The order is closed or cancelled: nothing can change any more. */
  locked: boolean;
  late: boolean;
  progress: ProductionProgress;
  lines: ProductionLine[];
  workload: ProductionLoad[];
  /** Failed items without a replacement. */
  blocked?: number;
  /** Tasks left on the order and the groups; the order is ready once none is left. */
  open_tasks?: number;
  activity: ProductionEvent[];
  /** update (order changes, groups, designs, notes), update_task (statuses), report_failure, print. */
  capabilities?: Record<string, boolean>;
}

export interface ItemFilters {
  /** Order line. */
  line?: string;
  status?: ItemStatus | '';
  kind?: ItemKind;
  /** Only the groups and the units outside a group. */
  roots?: boolean;
  /** Options of this item. */
  host?: string;
  /** Members of this group. */
  parent?: string;
  q?: string;
}

/** Status given to chosen items, or to every item of a line. */
export interface ItemStatusInput {
  item_ids?: string[];
  line_id?: string;
  status: ItemStatus;
  waiting_reason?: WaitingReason;
  waiting_note?: string;
  include_options: boolean;
}

export interface ItemPatch {
  notes?: string;
  status?: ItemStatus;
  waiting_reason?: WaitingReason;
  waiting_note?: string;
  include_options?: boolean;
}

export interface TaskFilters {
  item?: string;
  assignee?: string;
  status?: TaskStatus;
  /** Only the tasks of the whole order. */
  order_level?: boolean;
}

export interface TaskInput {
  name: string;
  text?: string;
  assignee_id?: string;
}

export interface SyncResult {
  created: number;
  tasks: number;
  cancelled: number;
  /** Items that followed a change of their line. */
  updated: number;
  /** Items that differ from the order but stay, as work was done on them. */
  kept: number;
}

export interface PrintInput {
  item_ids?: string[];
  /** `checklist` draws the options with their state; without a template, the server chooses. */
  template?: string;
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
  order_id?: string;
  project_id?: string;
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

export interface DesignPatch {
  scope: DesignScope;
  line_id?: string;
  item_ids?: string[];
}
