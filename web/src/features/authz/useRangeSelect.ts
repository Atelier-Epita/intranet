import { type MouseEvent, useRef, useState } from 'react';

/**
 * Checkbox selection over an ordered list of ids: a shift-click extends the change (check or
 * uncheck) from the last toggled id to the clicked one. Spread `rangeProps` on the list wrapper
 * so the modifier key is known when the checkbox reports its change.
 */
export function useRangeSelect(ids: string[]) {
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const anchor = useRef<string | null>(null);
  const shift = useRef(false);

  function toggle(id: string, on: boolean) {
    const from = anchor.current === null ? -1 : ids.indexOf(anchor.current);
    const to = ids.indexOf(id);
    const range =
      shift.current && from >= 0 ? ids.slice(Math.min(from, to), Math.max(from, to) + 1) : [id];
    setSelected((prev) => {
      const next = new Set(prev);
      for (const x of range) {
        if (on) next.add(x);
        else next.delete(x);
      }
      return next;
    });
    anchor.current = id;
  }

  return {
    selected,
    toggle,
    clear: () => {
      setSelected(new Set());
      anchor.current = null;
    },
    rangeProps: {
      onClickCapture: (event: MouseEvent) => {
        shift.current = event.shiftKey;
      },
    },
  };
}
