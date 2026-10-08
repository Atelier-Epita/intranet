import { vi } from 'vitest';
import type { Person, Sheet } from '../api/borrowingTypes';
import type { Item, Location } from '../api/inventoryTypes';

export function item(overrides: Partial<Item> = {}): Item {
  return {
    id: 'i1',
    version: 3,
    kind: 'tool',
    name: 'Perceuse',
    site_id: 'paris',
    status: 'available',
    short_code: 'A-7K3QZ0MD',
    ...overrides,
  };
}

export function location(overrides: Partial<Location> = {}): Location {
  return { id: 'l1', site_id: 'paris', type: 'room', name: 'Salle A', ...overrides };
}

export function sheet(overrides: Partial<Sheet> = {}): Sheet {
  return {
    id: 's1',
    version: 1,
    site_id: 'paris',
    borrower: { kind: 'member', member_id: 'kc-1', display_name: 'Ada Lovelace' },
    lines: [{ item_id: 'i1', name: 'Perceuse', short_code: 'A-7K3QZ0MD' }],
    due_at: '2026-10-14T16:00:00Z',
    overdue: false,
    status: 'draft',
    checkout_photo_ids: [],
    returns: [],
    reminders: {},
    created_by: 'kc-1',
    created_at: '2026-10-07T08:00:00Z',
    updated_at: '2026-10-07T08:00:00Z',
    ...overrides,
  };
}

export function person(overrides: Partial<Person> = {}): Person {
  return {
    id: 'p1',
    display_name: 'Jean Dupont',
    document_type: 'fr_id_card',
    site_ids: ['paris'],
    channels: ['email'],
    has_photo: true,
    status: 'active',
    created_at: '2026-10-01T08:00:00Z',
    updated_at: '2026-10-01T08:00:00Z',
    ...overrides,
  };
}

/** Installs `URL.createObjectURL` / `revokeObjectURL` spies (absent from jsdom). */
export function stubObjectUrls() {
  const create = vi.fn(() => 'blob:mock');
  const revoke = vi.fn();
  Object.assign(URL, { createObjectURL: create, revokeObjectURL: revoke });
  return { create, revoke };
}
