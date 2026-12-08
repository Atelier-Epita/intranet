/** Textile order production (`services/projects/openapi.yaml`). */
export const ZONES = ['back', 'heart', 'front', 'sleeve', 'other'] as const;
export const TECHNIQUES = ['embroidery', 'flex', 'print', 'other'] as const;
export const ITEM_STATUSES = [
  'not_started',
  'started',
  'partial',
  'finished',
  'failed',
  'given',
] as const;

export type Zone = (typeof ZONES)[number];
export type Technique = (typeof TECHNIQUES)[number];
export type ItemStatus = (typeof ITEM_STATUSES)[number];
export type TaskStatus = 'todo' | 'claimed' | 'done' | 'failed';
export type TaskActionName = 'done' | 'fail' | 'reopen';

export interface Operation {
  /** Empty for an operation being added. */
  id: string;
  label: string;
  zone: Zone;
  technique: Technique;
  minutes: number;
  file_id?: string;
  notes?: string;
  personalised: boolean;
}

export interface ArticleInput {
  label: string;
  color: string;
  sizes: string[];
  operations: Operation[];
  mockup_file_ids: string[];
  sheet_file_id: string;
}

export interface Article {
  id: string;
  label: string;
  color?: string;
  sizes: string[];
  operations: Operation[];
  mockup_file_ids: string[];
  sheet_file_id?: string;
}

export interface Counts {
  todo: number;
  claimed: number;
  done: number;
  failed: number;
  mine: number;
  /** Open personalised tasks still without their machine file. */
  unprepared: number;
  remaining_minutes: number;
}

export interface OperationProgress extends Counts {
  project_id: string;
  article_id: string;
  operation_id: string;
}

export interface OrderRow extends Counts {
  project_id: string;
  name: string;
  status: string;
}

export interface OrderSummary {
  name: string;
  status: string;
  articles: Article[];
  operations: OperationProgress[];
  total: Counts;
  items: Partial<Record<ItemStatus, number>>;
  capabilities: { manage: boolean; produce: boolean };
}

export interface ItemInput {
  article_id: string;
  recipient: string;
  size: string;
  texts: Record<string, string>;
  quantity?: number;
}

export interface OrderItem {
  id: string;
  article_id: string;
  recipient: string;
  size: string;
  texts: Record<string, string>;
  status: ItemStatus;
  source?: string;
  reserved_by?: string;
  reserved_at?: string;
  /** When the work on the next marking started. */
  step_at?: string;
}

export interface Task {
  id: string;
  item_id: string;
  operation_id: string;
  recipient: string;
  size: string;
  text?: string;
  /** Machine file made for this text. */
  file_id?: string;
  minutes: number;
  status: TaskStatus;
  assignee_id?: string;
  reason?: string;
}

export interface Marking extends Task {
  operation: Operation;
}

export interface OrderEvent {
  id: string;
  item_id: string;
  task_id?: string;
  operation_id?: string;
  user_id: string;
  type: 'reserve' | 'release' | TaskActionName;
  minutes: number;
  /** Whether `minutes` is meaningful. */
  timed: boolean;
  comment?: string;
  void?: boolean;
  at: string;
}

/** Everything needed to work on one item. */
export interface Garment extends OrderItem {
  project_id: string;
  project_name: string;
  project_status: string;
  article: string;
  color?: string;
  sheet_file_id?: string;
  mockup_file_ids: string[];
  markings: Marking[];
  history?: OrderEvent[];
}

export interface OperationStats {
  operation_id: string;
  article: string;
  label: string;
  technique: Technique;
  planned: number;
  /** 0 without sample. */
  average: number;
  samples: number;
  done: number;
  remaining: number;
  failures: number;
}

export interface OrderStats {
  done: number;
  remaining: number;
  failures: number;
  spent_minutes: number;
  planned_minutes: number;
  forecast_minutes: number;
  operations: OperationStats[];
  days: { day: string; done: number; minutes: number }[];
}

export interface TechniqueStats {
  technique: Technique;
  zone: Zone;
  samples: number;
  average: number;
  planned: number;
  done: number;
  failures: number;
}

export interface ImportReport {
  items: number;
  created: number;
  errors: { row: number; column: string; message: string }[];
}

export interface LinkState {
  open: boolean;
  link?: { expires_at: string };
  /** Only returned when the link is created. */
  token?: string;
}

export interface PublicOrder {
  name: string;
  expires_at: string;
  articles: {
    id: string;
    label: string;
    color?: string;
    sizes: string[];
    operations: { id: string; label: string; zone: Zone; personalised: boolean }[];
  }[];
  items: (Omit<ItemInput, 'quantity'> & { locked: boolean })[];
}
