import type { CsvDataset } from '../../api/inventoryTypes';

const ITEM_COLUMNS = [
  'name',
  'site',
  'kind',
  'description',
  'category',
  'brand',
  'model',
  'serial',
  'location',
  'status',
  'project_id',
  'tags',
  'supplier',
  'purchase_price',
  'purchase_date',
  'custom_fields',
  'required_training_type_ids',
];

const required = (c: string) => (c === 'name' || c === 'site' ? `${c}*` : c);

/** Columns of each import format (`services/inventory/openapi.yaml`); `*` marks required ones. */
export const IMPORT_COLUMNS: Record<CsvDataset, string[]> = {
  items: ITEM_COLUMNS.map(required),
  consumables: [
    ...ITEM_COLUMNS.filter(
      (c) => !['kind', 'status', 'required_training_type_ids'].includes(c),
    ).map(required),
    'unit*',
    'quantity',
    'low_stock_threshold',
    'unit_cost',
  ],
  locations: ['site*', 'path*', 'type*', 'description'],
};

/** Largest accepted CSV file. */
export const MAX_IMPORT_BYTES = 5 * 1024 * 1024;
