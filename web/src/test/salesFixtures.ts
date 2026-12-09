import type { Asset, Category, Product } from '../api/salesTypes';
import { Permissions } from '../lib/permissions';

/** Every sales permission (seller). */
export const SELLER = Object.values(Permissions).filter((p) => p.startsWith('sales.'));

export function category(o: Partial<Category> = {}): Category {
  return {
    id: 'C1',
    version: 1,
    name: 'Textile',
    description: '',
    attributes: [
      { key: 'size', label: 'Taille', type: 'enum', required: true, options: ['S', 'M'] },
      { key: 'material', label: 'Matière', type: 'text', required: false },
    ],
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function product(o: Partial<Product> = {}): Product {
  return {
    id: 'P1',
    version: 1,
    sku: 'TS-01',
    name: 'T-shirt brodé',
    description: '',
    kind: 'good',
    unit: 'pièce',
    price_cents: 1250,
    vat_rate_bp: 2000,
    active: true,
    category_id: 'C1',
    supplier_id: '',
    supplier_ref: '',
    inventory_item_id: '',
    attributes: { material: 'Coton' },
    variant_axes: ['size'],
    variants: [{ sku: 'TS-01-S', values: { size: 'S' }, price_delta_cents: 0, active: true }],
    components: [],
    tasks: [],
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}

export function asset(o: Partial<Asset> = {}): Asset {
  return {
    id: 'A1',
    version: 1,
    owner_type: 'product',
    owner_id: 'P1',
    file_id: 'F1',
    name: 'logo.dst',
    role: 'design',
    scope: 'order',
    notes: '',
    created_by: 'kc-1',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...o,
  };
}
