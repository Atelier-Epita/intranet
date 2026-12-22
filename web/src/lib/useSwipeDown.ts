import { useEffect, useRef, useState } from 'react';

/** Distance (px) or speed at release (px/ms) from which letting go closes the window. */
const CLOSE_DISTANCE = 110;
const CLOSE_SPEED = 0.4;
/** Time (ms) over which the speed at release is measured. */
const SPEED_WINDOW = 80;
/** Longer than the closing animation: a window still there then goes back to its place. */
const RETURN_DELAY = 400;

/** Areas with their own touch gestures. */
const OWN_GESTURE = 'input[type="range"], canvas, iframe, [data-no-swipe]';
const TYPED = 'textarea, input:not([type="search"], [type="radio"], [type="checkbox"])';

const atTop = (from: Element, root: Element) => {
  for (let el: Element | null = from; el && el !== root; el = el.parentElement) {
    if (el.scrollTop > 0) return false;
  }
  return true;
};

/**
 * Lets a finger drag a window down to close it; returns the ref of the element to move. The drag
 * starts anywhere as long as the content is scrolled to its top. Once a text was typed it only
 * starts from the header, so that scrolling a form never discards it.
 */
export function useSwipeDown<T extends HTMLElement>(onClose: () => void, enabled = true) {
  const [root, setRoot] = useState<T | null>(null);
  const close = useRef(onClose);
  useEffect(() => {
    close.current = onClose;
  });

  useEffect(() => {
    if (!root || !enabled) return;
    let start: { x: number; y: number; target: Element } | undefined;
    let pointer: PointerEvent | undefined;
    let dragged = 0;
    let recent: { y: number; at: number }[] = [];
    let typed = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const events = new AbortController();
    const on = <K extends keyof HTMLElementEventMap>(
      type: K,
      listener: (e: HTMLElementEventMap[K]) => void,
      options?: AddEventListenerOptions,
    ) => root.addEventListener(type, listener, { signal: events.signal, ...options });

    const place = (y: number, animated: boolean) => {
      root.style.transition = animated ? 'translate 200ms ease-out' : 'none';
      root.style.translate = y ? `0 ${y}px` : '';
    };

    on('pointerdown', (e) => {
      pointer = e;
    });
    on('input', (e) => {
      if ((e.target as Element).matches(TYPED)) typed = true;
    });
    on(
      'touchstart',
      (e) => {
        start = undefined;
        dragged = 0;
        recent = [{ y: 0, at: e.timeStamp }];
        const touch = e.touches[0];
        const target = e.target as Element;
        if (!touch || e.touches.length > 1 || window.innerWidth >= 640) return;
        if (target.closest(OWN_GESTURE) || !atTop(target, root)) return;
        if (typed && !target.closest('[data-swipe-handle]')) return;
        start = { x: touch.clientX, y: touch.clientY, target };
      },
      { passive: true },
    );
    on(
      'touchmove',
      (e) => {
        const touch = e.touches[0];
        if (!start || !touch) return;
        const x = touch.clientX - start.x;
        const y = touch.clientY - start.y;
        if (!dragged) {
          if (Math.hypot(x, y) < 3) return;
          // Sideways (tabs) or upwards (scrolling): not a swipe down.
          if (y <= Math.abs(x) || !e.cancelable) {
            start = undefined;
            return;
          }
          // The finger may have started on a button: it must not be pressed on release.
          start.target.dispatchEvent(
            new PointerEvent('pointercancel', {
              bubbles: true,
              pointerId: pointer?.pointerId,
              pointerType: 'touch',
            }),
          );
        }
        e.preventDefault();
        dragged = Math.max(y, 1);
        recent = [
          ...recent.filter((m) => e.timeStamp - m.at < SPEED_WINDOW),
          { y, at: e.timeStamp },
        ];
        place(dragged, false);
      },
      { passive: false },
    );
    const end = (e: TouchEvent) => {
      if (!start || !dragged) return;
      const from = recent.find((m) => e.timeStamp - m.at < SPEED_WINDOW);
      const speed = from ? (dragged - from.y) / Math.max(e.timeStamp - from.at, 1) : 0;
      const closes =
        e.type === 'touchend' &&
        (dragged > CLOSE_DISTANCE || (speed > CLOSE_SPEED && dragged > 30));
      start = undefined;
      if (!closes) return place(0, true);
      close.current();
      timer = setTimeout(() => place(0, true), RETURN_DELAY);
    };
    on('touchend', end);
    on('touchcancel', end);
    on(
      'click',
      (e) => {
        if (!dragged) return;
        e.preventDefault();
        e.stopPropagation();
      },
      { capture: true },
    );
    return () => {
      events.abort();
      clearTimeout(timer);
    };
  }, [root, enabled]);

  return setRoot;
}
