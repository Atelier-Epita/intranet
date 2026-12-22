import { useState } from 'react';
import type { PaginationProps } from '../components/Pagination';

/**
 * Cursor pagination state of a list; it goes back to the first page whenever `resetKey`
 * changes (filters, search).
 */
export function useCursorPagination(resetKey = '') {
  // Cursors of the pages opened after the first one: "previous" works with forward-only cursors.
  const [cursors, setCursors] = useState<string[]>([]);
  const [key, setKey] = useState(resetKey);
  if (key !== resetKey) {
    setKey(resetKey);
    setCursors([]);
  }

  const props = (nextCursor: string | undefined): PaginationProps => ({
    hasPrevious: cursors.length > 0,
    hasNext: Boolean(nextCursor),
    onPrevious: () => setCursors(cursors.slice(0, -1)),
    onNext: () => nextCursor && setCursors([...cursors, nextCursor]),
    page: cursors.length + 1,
  });

  return { cursor: cursors.at(-1), props };
}
