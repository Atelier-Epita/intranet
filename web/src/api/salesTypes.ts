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

// Promotions.

export const PROMOTION_KINDS = ['percent', 'fixed'] as const;
export type PromotionKind = (typeof PROMOTION_KINDS)[number];

export const PROMOTION_SCOPES = ['order', 'line', 'product', 'category'] as const;
export type PromotionScope = (typeof PROMOTION_SCOPES)[number];

export const PROMOTION_STACKINGS = ['cumulative', 'exclusive'] as const;
export type PromotionStacking = (typeof PROMOTION_STACKINGS)[number];

export interface PromotionInput {
  name: string;
  description: string;
  code: string;
  kind: PromotionKind;
  /** Basis points (percent) or cents (fixed). */
  value: number;
  scope: PromotionScope;
  product_ids: string[];
  category_ids: string[];
  starts_on: string;
  ends_on: string;
  min_order_cents: number;
  stacking: PromotionStacking;
  active: boolean;
}

export interface Promotion extends PromotionInput {
  id: string;
  version: number;
  created_by: string;
  created_at: string;
  updated_at: string;
  deleted_at?: string;
}

export interface PromotionFilters {
  q?: string;
  active?: 'true' | 'false';
  deleted?: boolean;
}

// Orders.

export const ORDER_STATUSES = [
  'draft',
  'confirmed',
  'in_production',
  'ready',
  'delivered',
  'closed',
  'cancelled',
] as const;
export type OrderStatus = (typeof ORDER_STATUSES)[number];

export const SOURCINGS = ['resold', 'customer_supplied', 'service_only'] as const;
export type Sourcing = (typeof SOURCINGS)[number];

export const INVOICE_MODES = ['full', 'deposit', 'delivery'] as const;
export type InvoiceMode = (typeof INVOICE_MODES)[number];

export interface OrderLineInput {
  id?: string;
  product_id?: string;
  variant_sku?: string;
  description?: string;
  quantity: number;
  unit?: string;
  unit_price_cents?: number;
  vat_rate_bp?: number;
  discount_bp: number;
  sourcing: Sourcing;
  attributes: Record<string, string>;
  file_ids: string[];
}

export interface PromotionUse {
  promotion_id?: string;
  code?: string;
  lines?: number[];
}

export interface OrderInput {
  site_id: string;
  customer_id: string;
  subject: string;
  notes: string;
  delivery_date: string;
  lines: OrderLineInput[];
  promotions: PromotionUse[];
  reason: string;
}

export interface OrderLine {
  id: string;
  parent_line_id?: string;
  per_parent?: number;
  product_id?: string;
  category_id?: string;
  sku?: string;
  variant_sku?: string;
  description: string;
  details?: string;
  quantity: number;
  unit?: string;
  unit_price_cents: number;
  vat_rate_bp: number;
  discount_bp: number;
  sourcing: Sourcing;
  inventory_item_id?: string;
  attributes: Record<string, string>;
  file_ids: string[];
  received_quantity: number;
  receipt_notes?: string;
  receipt_file_ids?: string[];
  net_cents: number;
  discount_cents: number;
  invoiced_quantity: number;
  invoiced_discount_cents: number;
}

export interface AppliedPromotion {
  promotion_id: string;
  name: string;
  code?: string;
  kind: PromotionKind;
  value: number;
  scope: PromotionScope;
  stacking: PromotionStacking;
  min_order_cents: number;
  line_ids?: string[];
  cents: number;
  allocations: { line_id: string; cents: number }[];
}

export interface OrderDocument {
  key: string;
  id?: string;
  kind: 'quote' | 'invoice' | 'credit_note';
  mode?: InvoiceMode | 'quote';
  number?: string;
  status: string;
  gross_cents: number;
  paid_cents: number;
  deposit_bp?: number;
  revision: number;
  deleted: boolean;
  created_at: string;
}

export interface OrderTotals {
  goods_cents: number;
  discount_cents: number;
  net_cents: number;
  vat_cents: number;
  gross_cents: number;
  breakdown: { rate_bp: number; base_cents: number; vat_cents: number }[];
}

export interface Order {
  id: string;
  version: number;
  site_id: string;
  number: string;
  status: OrderStatus;
  customer_id?: string;
  /** Project created for the production of the order. */
  project_id?: string;
  subject: string;
  notes: string;
  delivery_date?: string;
  lines: OrderLine[];
  promotions: AppliedPromotion[];
  totals: OrderTotals;
  revision: number;
  documents: OrderDocument[];
  /** What the caller may do now (edit, delete, confirm, cancel, advance, quote, invoice, receive). */
  capabilities: Record<string, boolean>;
  next_status?: OrderStatus;
  created_by: string;
  created_at: string;
  updated_at: string;
  confirmed_at?: string;
}

export interface OrderFilters {
  site?: string;
  status?: string;
  customer?: string;
  q?: string;
}

export interface OrderRevision {
  id: string;
  order_id: string;
  revision: number;
  reason: string;
  order: Order;
  created_by: string;
  created_at: string;
}

export interface InvoiceRequest {
  mode: InvoiceMode;
  deposit_bp?: number;
  lines?: { line_id: string; quantity: number }[];
  service_date?: string;
  notes?: string;
}

export interface ReceiptInput {
  received_quantity: number;
  notes: string;
  file_ids: string[];
}
