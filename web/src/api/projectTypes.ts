/** Project lifecycle statuses (`services/projects/openapi.yaml`). */
export const PROJECT_STATUSES = [
  'draft',
  'quoted',
  'in_progress',
  'delivered',
  'invoiced',
  'closed',
  'cancelled',
] as const;
export type ProjectStatus = (typeof PROJECT_STATUSES)[number];

export const NEED_KINDS = ['material', 'tool', 'consumable', 'product'] as const;
export type NeedKind = (typeof NEED_KINDS)[number];

export const NEED_STATUSES = ['planned', 'requested', 'ordered', 'available'] as const;
export type NeedStatus = (typeof NEED_STATUSES)[number];

/** Optional parts of a project; the overview, the members and the keys are always there. */
export const PROJECT_MODULES = [
  'needs',
  'products',
  'costs',
  'treasury',
  'files',
  'events',
  'inventory',
  'production',
] as const;
export type ProjectModule = (typeof PROJECT_MODULES)[number];

export const PRESET_PURPOSES = ['general', 'sales'] as const;
export type PresetPurpose = (typeof PRESET_PURPOSES)[number];

/** Need added to the projects created from a preset. */
export interface PresetNeed {
  kind: NeedKind;
  description: string;
  quantity: number;
  unit?: string;
}

export interface ProjectPresetInput {
  name: string;
  description: string;
  purpose: PresetPurpose;
  /** In display order. */
  modules: ProjectModule[];
  /** Module opened first. */
  default_module?: ProjectModule | '';
  tags: string[];
  needs: PresetNeed[];
  /** One default by purpose. */
  is_default: boolean;
  position: number;
}

export interface ProjectPreset extends ProjectPresetInput {
  id: string;
  version: number;
  created_at: string;
  updated_at: string;
}

/** Provisioning of the default project roles in authz. */
export interface ProjectRoles {
  state: 'pending' | 'ready';
  manager_role_id?: string;
  participant_role_id?: string;
  attempts?: number;
  last_error?: string;
  next_attempt_at?: string;
}

/** What the caller may do on a project (single project reads only). */
export interface ProjectCapabilities {
  update?: boolean;
  delete?: boolean;
  manage_roles?: boolean;
  manage_api_keys?: boolean;
  files_read?: boolean;
  files_write?: boolean;
  edit_needs?: boolean;
}

export interface Project {
  id: string;
  version: number;
  site_id: string;
  name: string;
  description: string;
  owner_id: string;
  owner_erased?: boolean;
  status: ProjectStatus;
  customer_id?: string;
  /** Sales order produced by the project. */
  order_id?: string;
  /** Preset the project was created from. */
  preset_id?: string;
  /** Modules shown, in order; hiding one keeps its data. */
  modules: ProjectModule[];
  /** Module the project opens on; the overview when absent. */
  default_module?: ProjectModule;
  tags: string[];
  member_ids: string[];
  roles: ProjectRoles;
  created_at: string;
  updated_at: string;
  status_changed_at?: string;
  capabilities?: ProjectCapabilities;
}

export interface ProjectInput {
  name: string;
  description?: string;
  site_id: string;
  customer_id?: string;
  tags?: string[];
  order_id?: string;
  /** Default: the default preset of the purpose. */
  preset_id?: string;
  /** Replaces the modules of the preset. */
  modules?: ProjectModule[];
}

export type ProjectPatch = Partial<Omit<ProjectInput, 'site_id' | 'order_id' | 'preset_id'>>;

export interface ProjectFilters {
  site?: string;
  status?: ProjectStatus;
  mine?: boolean;
  q?: string;
  tag?: string;
  customer?: string;
}

export interface NeedInput {
  kind: NeedKind;
  description: string;
  quantity: number;
  unit?: string;
  item_id?: string;
  status?: NeedStatus;
  purchase_request_id?: string;
}

export interface Need extends NeedInput {
  id: string;
  project_id: string;
  status: NeedStatus;
  unit: string;
  created_at: string;
  updated_at: string;
}

export interface ProductInput {
  name: string;
  quantity: number;
  done_quantity?: number;
  notes?: string;
}

export interface Product extends ProductInput {
  id: string;
  project_id: string;
  done_quantity: number;
  notes: string;
  created_at: string;
  updated_at: string;
}

export interface CostEntryInput {
  label: string;
  amount_cents: number;
  currency?: 'EUR';
  /** YYYY-MM-DD */
  date: string;
}

export interface CostEntry extends CostEntryInput {
  id: string;
  project_id: string;
  currency: 'EUR';
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface InventoryCostLine {
  item_id: string;
  name?: string;
  unit: string;
  quantity: number;
  /** Absent without the right to see the cost of the item. */
  cost_cents?: number;
}

export interface ProjectCosts {
  project_id: string;
  currency: 'EUR';
  total_cents: number;
  manual: { total_cents: number; count: number };
  inventory: { available: boolean; total_cents: number; lines: InventoryCostLine[] };
  purchases: { available: boolean; total_cents: number };
}
