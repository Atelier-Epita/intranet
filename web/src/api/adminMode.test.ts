import { afterEach, describe, expect, it, vi } from 'vitest';
import { isAdminMode, setAdminMode, subscribeAdminMode } from './adminMode';

afterEach(() => {
  vi.restoreAllMocks();
  setAdminMode(false);
});

describe('admin mode', () => {
  it('persists in sessionStorage and notifies subscribers', () => {
    const listener = vi.fn();
    const unsubscribe = subscribeAdminMode(listener);
    setAdminMode(true);
    expect(isAdminMode()).toBe(true);
    expect(sessionStorage.getItem('atl-admin-mode')).toBe('1');
    expect(listener).toHaveBeenCalledTimes(1);
    unsubscribe();
    setAdminMode(false);
    expect(sessionStorage.getItem('atl-admin-mode')).toBeNull();
    expect(listener).toHaveBeenCalledTimes(1);
  });

  it('keeps working when storage throws', () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('denied');
    });
    expect(() => setAdminMode(true)).not.toThrow();
    expect(isAdminMode()).toBe(true);
  });
});
