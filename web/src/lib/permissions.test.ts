import { describe, expect, it } from 'vitest';
import { NAV_ITEMS, visibleNavItems } from '../app/nav';
import { can, createCan, Permissions } from './permissions';

describe('can', () => {
  it('denies by default', () => {
    expect(can(undefined, Permissions.membersRead)).toBe(false);
    expect(can(null, Permissions.membersRead)).toBe(false);
    expect(can([], Permissions.membersRead)).toBe(false);
    expect(can(['members.member.write'], Permissions.membersRead)).toBe(false);
  });

  it('allows granted permissions and unrestricted actions', () => {
    expect(can([Permissions.membersRead], Permissions.membersRead)).toBe(true);
    expect(can([], undefined)).toBe(true);
  });

  it('does not treat prefixes as wildcards', () => {
    expect(can(['members'], Permissions.membersRead)).toBe(false);
  });
});

describe('createCan', () => {
  it('binds a permission list', () => {
    const check = createCan([Permissions.financeRead]);
    expect(check(Permissions.financeRead)).toBe(true);
    expect(check(Permissions.rolesRead)).toBe(false);
    expect(check()).toBe(true);
    expect(createCan(undefined)(Permissions.financeRead)).toBe(false);
  });
});

describe('visibleNavItems', () => {
  it('shows only the dashboard without permissions', () => {
    expect(visibleNavItems(createCan([])).map((i) => i.key)).toEqual(['dashboard']);
  });

  it('shows every module with every permission', () => {
    expect(visibleNavItems(createCan(Object.values(Permissions)))).toHaveLength(NAV_ITEMS.length);
  });

  it('filters by permission', () => {
    const keys = visibleNavItems(
      createCan([Permissions.inventoryRead, Permissions.borrowingRead]),
    ).map((i) => i.key);
    expect(keys).toEqual(['dashboard', 'inventory', 'borrowing']);
  });

  it('shows borrowing to sheet creators and approvers without read', () => {
    for (const p of [Permissions.borrowingCreate, Permissions.borrowingApprove]) {
      const keys = visibleNavItems(createCan([p])).map((i) => i.key);
      expect(keys).toEqual(['dashboard', 'borrowing']);
    }
  });
});
