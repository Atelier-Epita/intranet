import type { Need, Product, Project } from '../api/projectTypes';

export const PROJECT_ID = '01J00000000000000000000PRJ';

/** A project owned by the test user (`kc-1`) with every capability. */
export function project(overrides: Partial<Project> = {}): Project {
  return {
    id: PROJECT_ID,
    version: 3,
    site_id: 'paris',
    name: 'Robot danseur',
    description: 'Un robot pour la fête de la science',
    owner_id: 'kc-1',
    status: 'draft',
    modules: ['needs', 'products', 'costs', 'treasury', 'files', 'events', 'inventory'],
    tags: ['robotique'],
    member_ids: ['kc-1', 'kc-9'],
    roles: { state: 'ready', manager_role_id: 'R1', participant_role_id: 'R2' },
    created_at: '2026-10-01T10:00:00Z',
    updated_at: '2026-10-02T10:00:00Z',
    capabilities: {
      update: true,
      delete: true,
      manage_roles: true,
      manage_api_keys: true,
      files_read: true,
      files_write: true,
      edit_needs: true,
    },
    ...overrides,
  };
}

export function need(overrides: Partial<Need> = {}): Need {
  return {
    id: 'N1',
    project_id: PROJECT_ID,
    kind: 'material',
    description: 'Contreplaqué 5 mm',
    quantity: 2,
    unit: 'sheet',
    status: 'planned',
    created_at: '2026-10-01T10:00:00Z',
    updated_at: '2026-10-01T10:00:00Z',
    ...overrides,
  };
}

export function product(overrides: Partial<Product> = {}): Product {
  return {
    id: 'P1',
    project_id: PROJECT_ID,
    name: 'Bras articulé',
    quantity: 4,
    done_quantity: 1,
    notes: '',
    created_at: '2026-10-01T10:00:00Z',
    updated_at: '2026-10-01T10:00:00Z',
    ...overrides,
  };
}
