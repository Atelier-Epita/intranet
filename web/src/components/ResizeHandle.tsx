import { cx } from '@ui/utils/cx';
import { type KeyboardEvent, type PointerEvent, useRef } from 'react';
import { rootFontSize } from '../lib/rootFontSize';

const STEP = 1;

export interface ResizeHandleProps {
  /** Accessible name: what is resized. */
  label: string;
  /** Width in rem, as announced; the pointer starts from the width on screen. */
  value: number;
  min: number;
  max: number;
  /** New width in rem, or undefined to go back to the default one. */
  onResize: (width: number | undefined) => void;
  /** The element is centred: it grows on both sides, twice as fast as the pointer. */
  centred?: boolean;
  /** Narrower widths fold the parent to `min`: one step to the right unfolds it. */
  unfoldAt?: number;
  className?: string;
}

/**
 * Right edge of its parent, dragged to resize it. Arrows, Home and End do the same from the
 * keyboard; a double click or Enter restores the default width.
 */
export function ResizeHandle({
  label,
  value,
  min,
  max,
  onResize,
  centred = false,
  unfoldAt = min,
  className,
}: ResizeHandleProps) {
  const drag = useRef<{ x: number; width: number } | null>(null);
  const resize = (width: number) =>
    onResize(Math.round(Math.min(max, Math.max(min, width)) * 100) / 100);
  const widthOnScreen = (handle: HTMLElement) =>
    (handle.parentElement?.getBoundingClientRect().width ?? 0) / rootFontSize() || value;

  function onPointerDown(e: PointerEvent<HTMLDivElement>) {
    if (e.button !== 0) return;
    // Neither a text selection nor a native drag.
    e.preventDefault();
    e.currentTarget.focus({ preventScroll: true });
    e.currentTarget.setPointerCapture(e.pointerId);
    drag.current = { x: e.clientX, width: widthOnScreen(e.currentTarget) };
  }

  function onPointerMove(e: PointerEvent<HTMLDivElement>) {
    if (!drag.current) return;
    const moved = ((e.clientX - drag.current.x) / rootFontSize()) * (centred ? 2 : 1);
    if (moved) resize(drag.current.width + moved);
  }

  function stop() {
    drag.current = null;
  }

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    const width = widthOnScreen(e.currentTarget);
    if (e.key === 'ArrowLeft') resize(width - STEP);
    else if (e.key === 'ArrowRight') resize(Math.max(width + STEP, unfoldAt));
    else if (e.key === 'Home') resize(min);
    else if (e.key === 'End') resize(max);
    else if (e.key === 'Enter') onResize(undefined);
    else return;
    e.preventDefault();
  }

  return (
    // biome-ignore lint/a11y/useSemanticElements: a window splitter is a focusable separator, not a rule.
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      aria-valuenow={Math.round(value)}
      aria-valuemin={min}
      aria-valuemax={max}
      tabIndex={0}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={stop}
      onPointerCancel={stop}
      onLostPointerCapture={stop}
      onDoubleClick={() => onResize(undefined)}
      onKeyDown={onKeyDown}
      className={cx(
        'group/resize absolute inset-y-0 -right-1.5 z-10 flex w-3 cursor-col-resize touch-none items-center justify-center outline-hidden',
        className,
      )}
      data-ui
    >
      <span
        aria-hidden="true"
        className="h-10 w-1 rounded-full bg-quaternary transition-colors group-hover/resize:bg-brand-500 group-focus-visible/resize:bg-brand-500 group-focus-visible/resize:outline-2 group-focus-visible/resize:outline-focus-ring group-active/resize:bg-brand-500"
      />
    </div>
  );
}
