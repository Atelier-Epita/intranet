import { useEffect, useState } from 'react';
import { useSession } from '../../app/SessionContext';
import type { Borrower } from './BorrowerStep';
import { defaultDue, type PickedItem } from './queries';

const KEY = 'atl-borrowing-draft';
/** An untouched draft is forgotten after this delay: it names the borrower. */
const MAX_AGE_MS = 2 * 60 * 60 * 1000;

export type Step = 'borrower' | 'items' | 'due';

/** Create-flow state kept in this tab while the user scans labels or reloads. */
export interface Draft {
  step: Step;
  borrower?: Borrower;
  items: PickedItem[];
  due: string;
  purpose: string;
  project: string;
  /** Site of a draft created before any item is picked. */
  site?: string;
}

/** Stored form: a draft only opens for the user who started it. */
type StoredDraft = Partial<Draft> & { user?: string; at?: number };

export function emptyDraft(): Draft {
  return { step: 'borrower', items: [], due: defaultDue(), purpose: '', project: '' };
}

function load(userId: string): Draft {
  try {
    const raw = sessionStorage.getItem(KEY);
    if (raw) {
      const { user, at, ...draft } = JSON.parse(raw) as StoredDraft;
      const fresh = typeof at === 'number' && Date.now() - at < MAX_AGE_MS;
      if (user === userId && fresh) return { ...emptyDraft(), ...draft };
      sessionStorage.removeItem(KEY);
    }
  } catch {
    // Ignore unreadable or unavailable storage.
  }
  return emptyDraft();
}

/** Draft state persisted in sessionStorage (best effort). */
export function useDraft() {
  const userId = useSession().me.id;
  const [draft, setDraft] = useState<Draft>(() => load(userId));
  useEffect(() => {
    try {
      sessionStorage.setItem(KEY, JSON.stringify({ ...draft, user: userId, at: Date.now() }));
    } catch {
      // Storage unavailable: the state lives in memory only.
    }
  }, [draft, userId]);
  return [draft, setDraft] as const;
}

export function clearDraft(): void {
  try {
    sessionStorage.removeItem(KEY);
  } catch {
    // Ignore.
  }
}
