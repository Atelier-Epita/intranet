import { type ReactNode, useEffect, useRef, useState } from 'react';
import { type LinePlace, rootOf, type TreeLine } from './lineOrder';

export interface LineSelection {
  /** Key of the line picked in the tree. */
  selected: string | undefined;
  select: (key: string) => void;
  /** Put it on the element holding the editors: the picked one scrolls into view. */
  editors: React.RefObject<HTMLDivElement | null>;
}

/**
 * Line being edited: the one picked, else the first; the first line with an error is picked when
 * the errors change.
 */
export function useLineSelection<L extends TreeLine>(
  places: readonly LinePlace<L>[],
  hasError: (place: LinePlace<L>) => boolean,
  initial?: string,
): LineSelection & { root: string | undefined } {
  const [picked, setPicked] = useState(initial);
  const [shown, setShown] = useState(initial ? 1 : 0);
  const editors = useRef<HTMLDivElement>(null);
  const failing = places.find(hasError)?.line.key;
  const [failed, setFailed] = useState(failing);
  const select = (key: string) => {
    setPicked(key);
    setShown((n) => n + 1);
  };
  if (failing !== failed) {
    setFailed(failing);
    if (failing) select(failing);
  }
  const known = places.some((p) => p.line.key === picked);
  const selected = known ? picked : places[0]?.line.key;

  // biome-ignore lint/correctness/useExhaustiveDependencies: only when a line is picked, not at each edit.
  useEffect(() => {
    if (shown === 0 || !selected) return;
    const line = [...(editors.current?.querySelectorAll<HTMLElement>('[data-line]') ?? [])].find(
      (el) => el.dataset.line === selected,
    );
    line?.focus({ preventScroll: true });
    line?.scrollIntoView?.({ block: 'nearest' });
  }, [shown]);

  const lines = places.map((p) => p.line);
  return { selected, select, editors, root: selected && rootOf(lines, selected) };
}

/** Tree of the lines beside the editor of the picked one, above it when the window is narrow. */
export function LinesLayout({
  tree,
  editors,
  children,
}: {
  /** Omitted while there is a single plain line. */
  tree?: ReactNode;
  editors: LineSelection['editors'];
  children: ReactNode;
}) {
  return (
    <div
      className={
        tree ? 'grid items-start gap-3 @3xl:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]' : undefined
      }
    >
      {tree && (
        // The "Move to…" form of the tree is not the one around the lines: its submission stops here.
        <div className="min-w-0 @3xl:sticky @3xl:top-0" onSubmit={(e) => e.stopPropagation()}>
          {tree}
        </div>
      )}
      <div key="editors" ref={editors} className="@container min-w-0">
        {children}
      </div>
    </div>
  );
}
