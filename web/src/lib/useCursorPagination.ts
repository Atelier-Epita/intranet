import { useState } from 'react';
import type { PaginationProps } from '../components/Pagination';
import { type CursorState, hasPreviousPage, nextPage, previousPage } from './cursorTrail';

/**
 * Cursor pagination state of a list; it goes back to the first page whenever `resetKey`
 * changes (filters, search).
 */
export function useCursorPagination(resetKey = '') {
  const [state, setState] = useState<CursorState>({});
  const [key, setKey] = useState(resetKey);
  if (key !== resetKey) {
    setKey(resetKey);
    setState({});
  }
  const depth = state.trail === undefined ? 0 : state.trail.split('~').length;

  function props(nextCursor: string | undefined): PaginationProps {
    return {
      hasPrevious: hasPreviousPage(state),
      hasNext: Boolean(nextCursor),
      onPrevious: () => setState(previousPage(state)),
      onNext: () => nextCursor && setState(nextPage(state, nextCursor)),
      page: depth + 1,
    };
  }

  return { cursor: state.cursor, props, reset: () => setState({}) };
}
