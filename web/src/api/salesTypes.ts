/** Types of the sales service (`services/sales/openapi.yaml`). */
import type {
  Personalization,
  PersonalizationField,
  PersonalizationInput,
} from './personalizationTypes';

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
  /** Axis of the new articles: chosen when selling, with its own prices. */
  variant?: boolean;
}

export const PRICE_MODES = ['fixed', 'amount', 'percent', 'inherit'] as const;
export type PriceMode = (typeof PRICE_MODES)[number];

/**
 * How a sale price is set: typed, cost plus an amount or a percentage, or as the level above does.
 * `value` holds cents, or basis points for `percent`; '' in a category keeps the rule of its parent.
 */
export interface PriceRule {
  mode: PriceMode | '';
  value: number;
}

/** Category whose articles (and those of its descendants) can be sold as options. */
export interface OptionGroup {
  category_id: string;
  required: boolean;
  /** Distinct options per line; 0 = unlimited. */
  max: number;
}

/** Option group with the name of its category, own or inherited. */
export interface EffectiveOptionGroup extends OptionGroup {
  name: string;
}

/** Prefill of the articles created in a category; only `pricing` is followed by existing ones. */
export interface CategoryDefaults {
  kind?: ProductKind | '';
  unit?: string;
  vat_rate_bp?: number | null;
  sourcing?: Sourcing | '';
  tasks?: TaskTemplate[];
  pricing?: PriceRule;
  /** VAT paid on the purchases and not recovered. */
  cost_vat_rate_bp?: number | null;
}

export interface CategoryInput {
  name: string;
  description: string;
  /** '' for a root category. */
  parent_id: string;
  /** Declared here only: see `EffectiveCategory` for the inherited ones. */
  attributes: Attribute[];
  option_groups: OptionGroup[];
  fields: PersonalizationField[];
  defaults: CategoryDefaults;
}

export interface Category extends CategoryInput {
  id: string;
  version: number;
  /** Rank among the categories of the same parent (ties by ID). */
  position: number;
  created_by: string;
  created_at: string;
  updated_at: string;
  deleted_at?: string;
}

/** What the articles of a category get: its own settings and the inherited ones. */
export interface EffectiveCategory {
  attributes: Attribute[];
  option_groups: EffectiveOptionGroup[];
  fields: PersonalizationField[];
  defaults: CategoryDefaults;
}

/** What can be chosen when selling a product: own and inherited fields and option groups. */
export interface ProductConfiguration {
  fields: PersonalizationField[];
  option_groups: EffectiveOptionGroup[];
}

/** New place of a category; categories and products are ranked separately. */
export interface CategoryMove {
  id: string;
  version: number;
  parent_id: string;
  position: number;
}

export interface ProductMove {
  id: string;
  version: number;
  category_id: string;
  position: number;
}

/** Atomic reorganisation of the catalogue, at most 500 moves in total. */
export interface ArrangeInput {
  categories: CategoryMove[];
  products: ProductMove[];
}

export interface ArrangeResult {
  categories: Category[];
  products: Product[];
}

export interface VariantInput {
  sku: string;
  values: Record<string, string>;
  /** Supplier price excluding VAT; the one of the article by default. */
  cost_cents?: number;
  pricing: PriceRule;
  inventory_item_id?: string;
  active: boolean;
}

export interface Variant extends VariantInput {
  /** Computed by the server. */
  price_cents: number;
  full_cost_cents?: number;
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
  /** Typed when `pricing` is fixed, else computed by the server. */
  price_cents: number;
  pricing: PriceRule;
  vat_rate_bp: number;
  /** Supplier price excluding VAT. */
  cost_cents: number | null;
  /** VAT paid on the cost and not recovered; 0 when it is. */
  cost_vat_rate_bp: number;
  active: boolean;
  category_id: string;
  supplier_id: string;
  supplier_ref: string;
  /** Page of the article at the retailer. */
  supplier_url: string;
  inventory_item_id: string;
  attributes: Record<string, string>;
  /** Choices of this article, instead of those of its categories. */
  attribute_options: Record<string, string[]>;
  variant_axes: string[];
  variants: VariantInput[];
  components: Component[];
  tasks: TaskTemplate[];
  /** Added to the ones inherited from the category. */
  option_groups: OptionGroup[];
  fields: PersonalizationField[];
}

export interface Product
  extends Omit<ProductInput, 'cost_cents' | 'variants' | 'supplier_url' | 'attribute_options'> {
  id: string;
  version: number;
  /** Rank among the products of the category (ties by ID). */
  position: number;
  cost_cents?: number;
  /** Cost with the VAT not recovered. */
  full_cost_cents?: number;
  supplier_url?: string;
  attribute_options?: Record<string, string[]>;
  variants: Variant[];
  created_by: string;
  created_at: string;
  updated_at: string;
  deleted_at?: string;
}

export interface ProductFilters {
  q?: string;
  /** `none`: products without a category. Pages are ordered by position with this filter alone. */
  category_id?: string;
  /** With `category_id`: also the products of its subcategories, ordered by ID. */
  descendants?: boolean;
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
  /** Axis values of the variants it shows; none for the whole article. */
  values?: Record<string, string>;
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
  values?: Record<string, string>;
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
  /** Default: the one of the category, else by kind of article. */
  sourcing?: Sourcing;
  attributes: Record<string, string>;
  file_ids: string[];
  /** Options applied to the line; their quantity is per unit of this line. */
  options?: OrderLineInput[];
  personalization?: PersonalizationInput[];
}

export interface PromotionUse {
  promotion_id?: string;
  code?: string;
  /** Indexes of the covered lines (line scope). */
  lines?: number[];
  /** Paths of the covered options: "0.1" is the second option of the first line. */
  option_lines?: string[];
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

/**
 * Line of an order. The list is flat and depth-first: `parent_line_id` gives the tree. `quantity`
 * is the total, `per_parent` the quantity for one unit of the parent line.
 */
export interface OrderLine {
  id: string;
  /** Omitted: root line, or bundle component when an old line has a parent. */
  kind?: 'option' | 'component';
  parent_line_id?: string;
  per_parent?: number;
  personalization?: Personalization[];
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

/** Production summary of an order, fed by its project (read only). */
export interface OrderProduction {
  items: number;
  done: number;
  percent: number;
  waiting: number;
  in_progress: number;
  failed: number;
  /** Items blocked and tasks to finish: the order is ready once both are 0 (missing: 0). */
  blocked?: number;
  open_tasks?: number;
  lines: Record<string, { items: number; done: number }>;
  updated_at: string;
}

/** Line of the production plan of an order. */
export interface PlanLine {
  line_id: string;
  parent_line_id?: string;
  kind: 'item' | 'option' | 'component';
  product_id?: string;
  sku?: string;
  name: string;
  details?: string;
  quantity: number;
  per_parent?: number;
  sourcing?: Sourcing;
  attributes?: Record<string, string>;
  personalization?: Personalization[];
  file_ids?: string[];
  tasks?: TaskTemplate[];
  /** False for the lines without items to make (headings of a bundle, plain services). */
  producible: boolean;
}

/** What an order asks to produce, read by its project. */
export interface OrderPlan {
  order_id: string;
  number: string;
  status: OrderStatus;
  site_id: string;
  customer_id?: string;
  subject: string;
  revision: number;
  delivery_date?: string;
  lines: PlanLine[];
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
  /** Omitted without a project. */
  production?: OrderProduction;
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
