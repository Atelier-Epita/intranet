import { useRef } from 'react';

/** Last defined value: keeps the content of an overlay on screen while it closes. */
export function useLast<T>(value: T | undefined): T | undefined {
  const last = useRef(value);
  if (value !== undefined) last.current = value;
  return last.current;
}
