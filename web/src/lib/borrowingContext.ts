const KEY = 'atl-borrowing-context';
const MAX_AGE_MS = 2 * 60 * 60 * 1000;

/** Ongoing borrowing action a scanned label should return to (create flow, draft or return). */
export interface BorrowingContext {
  /** Intranet path of the action, e.g. `/app/emprunts/nouveau`. */
  path: string;
  at: number;
}

/** Remembers the ongoing borrowing action of this tab (sessionStorage, best effort). */
export function setBorrowingContext(path: string): void {
  try {
    sessionStorage.setItem(KEY, JSON.stringify({ path, at: Date.now() }));
  } catch {
    // Storage unavailable: scans then simply open the item page.
  }
}

/** Forgets the ongoing borrowing action. */
export function clearBorrowingContext(): void {
  try {
    sessionStorage.removeItem(KEY);
  } catch {
    // Ignore.
  }
}

/** Returns the ongoing action path when it is recent and points inside the borrowing module. */
export function getBorrowingContext(now = Date.now()): string | undefined {
  try {
    const raw = sessionStorage.getItem(KEY);
    if (!raw) return undefined;
    const ctx = JSON.parse(raw) as Partial<BorrowingContext>;
    if (typeof ctx.path !== 'string' || typeof ctx.at !== 'number') return undefined;
    if (now - ctx.at > MAX_AGE_MS || !/^\/app\/emprunts\/[A-Za-z0-9-]+$/.test(ctx.path)) {
      return undefined;
    }
    return ctx.path;
  } catch {
    return undefined;
  }
}
