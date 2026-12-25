import { setAdminMode } from '../api/adminMode';

const USER = 'atl-user';

/** Removes what this tab keeps for the signed-in user: drafts, ongoing actions, admin mode. */
export function clearPrivateData(): void {
  setAdminMode(false);
  try {
    sessionStorage.clear();
  } catch {
    // Storage unavailable: nothing was kept.
  }
}

/** Binds the tab to a user; what another user left in it is removed first. */
export function bindUser(userId: string): void {
  try {
    if (sessionStorage.getItem(USER) === userId) return;
    clearPrivateData();
    sessionStorage.setItem(USER, userId);
  } catch {
    // Storage unavailable: nothing is kept.
  }
}
