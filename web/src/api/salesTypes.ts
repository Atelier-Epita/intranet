/** Types of the sales service (`services/sales/openapi.yaml`). */

export const PRODUCT_KINDS = ['good', 'service', 'design'] as const;
export type ProductKind = (typeof PRODUCT_KINDS)[number];

export const TASK_MODES = ['per_order', 'per_unit'] as const;
export type TaskMode = (typeof TASK_MODES)[number];

export const ATTRIBUTE_TYPES = ['text', 'number', 'enum', 'bool', 'date'] as const;
export type AttributeType = (typeof ATTRIBUTE_TYPES)[number];

export const ASSET_ROLES = ['design', 'quote_text', 'reference', 'other'] as const;
export type AssetRole = (typeof ASSET_ROLES)[number];

export const ASSET_SCOPES = ['order', 'line', 'unit'] as const;
export type AssetScope = (typeof ASSET_SCOPES)[number];

export const BULK_ACTIONS = [
  'activate',
  'deactivate',
  'delete',
  'restore',
  'set_category',
] as const;
export type BulkAction = (typeof BULK_ACTIONS)[number];

/** Attribute of a category schema. */
export interface Attribute {
  key: string;
  label: string;
  type: AttributeType;
  required: boolean;
  options?: string[];
}

export interface Category {
  id: string;
  version: number;
  name: string;
  description: string;
  attributes: Attribute[];
  created_by: string;
  created_at: string;
  updated_at: string;
  deleted_at?: string;
}

export interface CategoryInput {
  name: string;
  description: string;
  attributes: Attribute[];
}

export interface Variant {
  sku: string;
  values: Record<string, string>;
  price_delta_cents: number;
  inventory_item_id?: string;
  active: boolean;
}

export interface Component {
  product_id: string;
  variant_sku?: string;
  quantity: number;
}

export interface TaskTemplate {
  name: string;
  mode: TaskMode;
  description?: string;
}

export interface ProductInput {
  sku: string;
  name: string;
  description: string;
  kind: ProductKind;
  unit: string;
  price_cents: number;
  vat_rate_bp: number;
  cost_cents: number | null;
  active: boolean;
  category_id: string;
  supplier_id: string;
  supplier_ref: string;
  inventory_item_id: string;
  attributes: Record<string, string>;
  variant_axes: string[];
  variants: Variant[];
  components: Component[];
  tasks: TaskTemplate[];
}

export interface Product extends Omit<ProductInput, 'cost_cents'> {
  id: string;
  version: number;
  cost_cents?: number;
  created_by: string;
  created_at: string;
  updated_at: string;
  deleted_at?: string;
}

export interface ProductFilters {
  q?: string;
  category_id?: string;
  kind?: ProductKind;
  active?: 'true' | 'false';
  deleted?: boolean;
}

export interface Asset {
  id: string;
  version: number;
  owner_type: string;
  owner_id: string;
  file_id: string;
  name: string;
  role: AssetRole;
  scope: AssetScope;
  notes: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface AssetInput {
  file_id?: string;
  name: string;
  role: AssetRole;
  scope: AssetScope;
  notes: string;
}

export interface BulkInput {
  ids: string[];
  action: BulkAction;
  category_id?: string;
}

export interface BulkResult {
  id: string;
  ok: boolean;
  code?: string;
  detail?: string;
}

/** Report of a CSV import (dry run or applied); nothing is written when `errors` is not empty. */
export interface SalesImportReport {
  dry_run: boolean;
  valid: number;
  errors: { line: number; column?: string; message: string }[] | null;
  lines?: { line: number; id?: string; status?: 'created' | 'updated'; error?: string }[];
}
