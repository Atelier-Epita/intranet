import { useEffect, useRef } from 'react';

/**
 * Handles once an item ID handed back by the QR route (`?ajout=<id>`), then calls `onAdded`
 * (which clears the URL parameter).
 */
export function useAddedItem(
  added: string | undefined,
  handle: (itemId: string) => void,
  onAdded?: () => void,
): void {
  const handled = useRef<string | undefined>(undefined);
  const handleRef = useRef(handle);
  handleRef.current = handle;
  const doneRef = useRef(onAdded);
  doneRef.current = onAdded;
  useEffect(() => {
    if (!added || handled.current === added) return;
    handled.current = added;
    handleRef.current(added);
    doneRef.current?.();
  }, [added]);
}
