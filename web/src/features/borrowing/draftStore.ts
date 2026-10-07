import { useEffect, useState } from 'react';
import type { Borrower } from './BorrowerStep';
import { defaultDue, type PickedItem } from './queries';

const KEY = 'atl-borrowing-draft';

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

export function emptyDraft(): Draft {
  return { step: 'borrower', items: [], due: defaultDue(), purpose: '', project: '' };
}

function load(): Draft {
  try {
    const raw = sessionStorage.getItem(KEY);
    if (raw) return { ...emptyDraft(), ...(JSON.parse(raw) as Partial<Draft>) };
  } catch {
    // Ignore unreadable or unavailable storage.
  }
  return emptyDraft();
}

/** Draft state persisted in sessionStorage (best effort). */
export function useDraft() {
  const [draft, setDraft] = useState<Draft>(load);
  useEffect(() => {
    try {
      sessionStorage.setItem(KEY, JSON.stringify(draft));
    } catch {
      // Storage unavailable: the state lives in memory only.
    }
  }, [draft]);
  return [draft, setDraft] as const;
}

export function clearDraft(): void {
  try {
    sessionStorage.removeItem(KEY);
  } catch {
    // Ignore.
  }
}
