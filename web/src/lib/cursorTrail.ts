/**
 * Cursor history kept in the URL so that "previous" works with forward-only cursors.
 * The trail holds the cursors of the previous pages; '' stands for the first page.
 */
export interface CursorState {
  cursor?: string;
  trail?: string;
}

const SEP = '~';

function split(trail?: string): string[] {
  return trail === undefined ? [] : trail.split(SEP);
}

export function hasPreviousPage(state: CursorState): boolean {
  return state.trail !== undefined;
}

export function nextPage(state: CursorState, nextCursor: string): CursorState {
  return { cursor: nextCursor, trail: [...split(state.trail), state.cursor ?? ''].join(SEP) };
}

export function previousPage(state: CursorState): CursorState {
  const parts = split(state.trail);
  const cursor = parts.pop();
  return { cursor: cursor || undefined, trail: parts.length ? parts.join(SEP) : undefined };
}
