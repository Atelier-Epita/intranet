const KEY = 'atl-admin-mode';
const listeners = new Set<() => void>();
let enabled = read();

function read(): boolean {
  try {
    return typeof sessionStorage !== 'undefined' && sessionStorage.getItem(KEY) === '1';
  } catch {
    return false;
  }
}

/** Whether admin mode is currently enabled for this browser tab. */
export function isAdminMode(): boolean {
  return enabled;
}

/** Enables or disables admin mode and persists it in sessionStorage when available. */
export function setAdminMode(value: boolean): void {
  enabled = value;
  try {
    if (value) sessionStorage.setItem(KEY, '1');
    else sessionStorage.removeItem(KEY);
  } catch {
    // Storage unavailable (private mode, disabled): keep the in-memory value only.
  }
  for (const listener of listeners) listener();
}

/** Subscribes to admin mode changes; returns the unsubscribe function. */
export function subscribeAdminMode(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}
