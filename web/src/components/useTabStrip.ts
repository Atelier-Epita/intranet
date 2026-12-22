import { useEffect, useRef } from 'react';

/** Fades the edge of a tab strip that hides more tabs; `useTabStrip` sets the attributes. */
export const STRIP_FADE = 'data-more-left:mask-l-from-85% data-more-right:mask-r-from-85%';

/**
 * Keeps the active tab of a horizontally scrolling strip visible (centred, without moving the
 * page) and marks the edges that hide more tabs with `data-more-left` / `data-more-right`.
 */
export function useTabStrip<E extends HTMLElement>(active: string) {
  const ref = useRef<E>(null);

  // biome-ignore lint/correctness/useExhaustiveDependencies: `active` changes which tab is current.
  useEffect(() => {
    const strip = ref.current;
    const tab = strip?.querySelector<HTMLElement>('[aria-current="page"], [aria-selected="true"]');
    if (!strip || !tab) return;
    const offset = tab.getBoundingClientRect().left - strip.getBoundingClientRect().left;
    strip.scrollLeft += offset - (strip.clientWidth - tab.offsetWidth) / 2;
  }, [active]);

  useEffect(() => {
    const strip = ref.current;
    if (!strip) return;
    const update = () => {
      const hidden = strip.scrollWidth - strip.clientWidth;
      strip.toggleAttribute('data-more-left', strip.scrollLeft > 1);
      strip.toggleAttribute('data-more-right', strip.scrollLeft < hidden - 1);
    };
    update();
    strip.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', update);
    return () => {
      strip.removeEventListener('scroll', update);
      window.removeEventListener('resize', update);
    };
  }, []);

  return ref;
}
