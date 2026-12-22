import { describe, expect, it } from 'vitest';
import { NAV_ITEMS, visibleNavItems } from '../app/nav';
import { createCan, Permissions } from './permissions';

describe('createCan', () => {
  it('denies by default', () => {
    for (const granted of [undefined, null, [], ['members.member.write']]) {
      expect(createCan(granted)(Permissions.membersRead)).toBe(false);
    }
  });

  it('allows granted permissions and unrestricted actions', () => {
    expect(createCan([Permissions.membersRead])(Permissions.membersRead)).toBe(true);
    expect(createCan([])()).toBe(true);
  });

  it('does not treat prefixes as wildcards', () => {
    expect(createCan(['members'])(Permissions.membersRead)).toBe(false);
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

  it('shows sales to production staff without catalogue access', () => {
    const keys = visibleNavItems(createCan([Permissions.salesItemRead])).map((i) => i.key);
    expect(keys).toEqual(['dashboard', 'sales']);
  });

  it('shows borrowing to sheet creators and approvers without read', () => {
    for (const p of [Permissions.borrowingCreate, Permissions.borrowingApprove]) {
      const keys = visibleNavItems(createCan([p])).map((i) => i.key);
      expect(keys).toEqual(['dashboard', 'borrowing']);
    }
  });
});
