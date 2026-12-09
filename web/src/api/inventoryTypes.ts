/** Types of the inventory API (`services/inventory/openapi.yaml`). */

export const ITEM_KINDS = ['tool', 'consumable', 'machine'] as const;
export type Kind = (typeof ITEM_KINDS)[number];

export const ITEM_STATUSES = [
  'available',
  'borrowed',
  'in_maintenance',
  'out_of_service',
  'lost',
] as const;
export type ItemStatus = (typeof ITEM_STATUSES)[number];

export const UNITS = ['piece', 'm', 'g', 'kg', 'ml', 'l', 'sheet'] as const;
export type Unit = (typeof UNITS)[number];

export const ISSUE_STATUSES = ['open', 'in_progress', 'resolved'] as const;
export type IssueStatus = (typeof ISSUE_STATUSES)[number];

export interface Purchase {
  price?: number;
  date?: string;
  supplier?: string;
}

export interface ItemFields {
  kind: Kind;
  name: string;
  description?: string;
  category?: string;
  brand?: string;
  model?: string;
  serial?: string;
  site_id: string;
  location_id?: string;
  project_id?: string;
  required_training_type_ids?: string[];
  photos?: string[];
  tags?: string[];
  purchase?: Purchase;
  custom_fields?: Record<string, string>;
  unit?: Unit;
  low_stock_threshold?: number;
  unit_cost?: number;
}

export interface ItemInput extends ItemFields {
  status?: ItemStatus;
  quantity?: number;
}

/** Partial update; site, location and status have dedicated endpoints. */
export interface ItemPatch {
  name?: string;
  description?: string;
  category?: string;
  brand?: string;
  model?: string;
  serial?: string;
  project_id?: string;
  required_training_type_ids?: string[];
  photos?: string[];
  tags?: string[];
  purchase?: Purchase;
  custom_fields?: Record<string, string>;
  low_stock_threshold?: number;
  clear_low_stock_threshold?: boolean;
  unit_cost?: number;
  version?: number;
}

export interface Reservation {
  key: string;
  quantity: number;
  reason?: string;
  created_at: string;
  updated_at: string;
}

export interface Item extends ItemFields {
  id: string;
  version: number;
  status: ItemStatus;
  short_code: string;
  quantity?: number;
  /** Quantity held by open reservations (available = quantity − reserved). */
  reserved?: number;
  reservations?: Reservation[];
  low_stock?: boolean;
  custody?: { sheet_id?: string; since?: string };
  use_count?: number;
  last_used_at?: string;
  created_at?: string;
  updated_at?: string;
  deleted_at?: string;
  purge_at?: string;
}

export interface ItemFilters {
  sort?: 'recent_usage';
  q?: string;
  site?: string;
  location?: string;
  kind?: Kind;
  status?: ItemStatus;
  category?: string;
  tag?: string;
  project?: string;
  low_stock?: boolean;
  include_deleted?: boolean;
}

export type BulkAction = 'update' | 'move' | 'status' | 'delete' | 'restore';

export interface ItemBulkInput {
  ids: string[];
  action: BulkAction;
  patch?: ItemPatch;
  site_id?: string;
  location_id?: string;
  status?: ItemStatus;
  reason?: string;
  force?: boolean;
}

export interface ItemBulkResult {
  results: { id: string; ok: boolean; error?: string }[];
}

export type MovementType = 'in' | 'out' | 'adjust';

export interface MovementInput {
  type: MovementType;
  quantity: number;
  reason?: string;
  project_id?: string;
  reference?: string;
  version?: number;
}

export interface Movement {
  id: string;
  at: string;
  actor_id?: string;
  item_id: string;
  type: MovementType;
  quantity: number;
  delta: number;
  balance: number;
  unit?: Unit;
  unit_cost?: number;
  project_id?: string;
  reference?: string;
  reason?: string;
}

export type HistoryKind =
  | 'borrow'
  | 'maintenance'
  | 'issue'
  | 'move'
  | 'edit'
  | 'status'
  | 'stock'
  | 'lifecycle';

export interface ItemHistoryEntry {
  id: string;
  kind: HistoryKind;
  type: string;
  at: string;
  actor_id?: string;
  aggregate_id?: string;
  data?: Record<string, unknown>;
}

export interface Location {
  id: string;
  site_id: string;
  parent_id?: string;
  type: string;
  name: string;
  description?: string;
  path?: string;
  depth?: number;
}

export interface LocationDetail extends Location {
  ancestors?: { id: string; name: string; type: string }[];
}

export interface LocationInput {
  site_id: string;
  parent_id?: string;
  type: string;
  name: string;
  description?: string;
}

export interface LocationType {
  id: string;
  site_id: string;
  key: string;
  name: string;
  order: number;
}

export interface LocationTypeInput {
  key: string;
  name: string;
  order?: number;
}

export interface SiteSettings {
  site_id: string;
  low_stock_alerts: boolean;
  updated_at?: string;
}

export interface PlanInput {
  item_id: string;
  title: string;
  description?: string;
  every_days?: number;
  every_uses?: number;
  assignee_id?: string;
  start_at?: string;
}

export interface Plan extends PlanInput {
  id: string;
  version: number;
  site_id: string;
  active: boolean;
  last_done_at?: string;
  next_due_at?: string;
  open_task?: { id: string; due_at?: string; reason?: string; created_at?: string };
}

export interface Task {
  id: string;
  plan_id: string;
  item_id: string;
  title: string;
  assignee_id?: string;
  due_at?: string;
  reason?: 'days' | 'uses';
}

export interface IssueInput {
  item_id: string;
  title: string;
  description?: string;
  photos?: string[];
}

export interface Issue extends IssueInput {
  id: string;
  version: number;
  site_id: string;
  status: IssueStatus;
  reported_by?: string;
  assignee_id?: string;
  resolution?: string;
  created_at?: string;
  resolved_at?: string;
}

export interface InventoryImportReport {
  dry_run: boolean;
  valid: number;
  errors?: { line: number; column?: string; message: string }[];
  lines?: { line: number; id?: string; short_code?: string; status?: string; error?: string }[];
}

/** CSV datasets of the inventory (each with its own import / export endpoints). */
export type CsvDataset = 'items' | 'consumables' | 'locations';

export interface PrintJob {
  template?: LabelTemplateID;
  item_id: string;
  short_code: string;
  copies: number;
}

export type LabelTemplateID = 'mini' | 'small' | 'medium' | 'large';

export interface LabelTemplate {
  id: LabelTemplateID;
  width_mm: number;
  height_mm: number;
  logo: boolean;
}
