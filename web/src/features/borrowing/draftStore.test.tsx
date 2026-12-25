import { act } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderApp } from '../../test/app';
import { type Draft, useDraft } from './draftStore';

const KEY = 'atl-borrowing-draft';

/** Opens the flow as a user and returns its draft state. */
function open(id: string) {
  const state = {} as { draft: Draft; set: ReturnType<typeof useDraft>[1] };
  function Probe() {
    [state.draft, state.set] = useDraft();
    return null;
  }
  const { unmount } = renderApp(<Probe />, { me: { id } });
  return { state, unmount };
}

function startDraft() {
  const { state, unmount } = open('kc-1');
  act(() => state.set((d) => ({ ...d, purpose: 'Expo' })));
  unmount();
}

describe('useDraft', () => {
  it('opens again for the user who started it', () => {
    startDraft();
    expect(open('kc-1').state.draft.purpose).toBe('Expo');
  });

  it('is never shown to another user', () => {
    startDraft();
    expect(open('kc-2').state.draft.purpose).toBe('');
    expect(sessionStorage.getItem(KEY)).not.toContain('Expo');
  });

  it('expires', () => {
    startDraft();
    vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 2 * 60 * 60 * 1000 + 1);
    expect(open('kc-1').state.draft.purpose).toBe('');
  });

  it('ignores a draft without owner', () => {
    sessionStorage.setItem(KEY, JSON.stringify({ purpose: 'Expo' }));
    expect(open('kc-1').state.draft.purpose).toBe('');
  });
});
