import { useEffect, useRef } from 'react';

/** Native scroll timelines where supported; a visible-only, rAF-coalesced fallback otherwise. */
export function useScrollAssembly() {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const node = ref.current;
    if (!node || CSS.supports('animation-timeline: view()')) return;
    const reduced = matchMedia('(prefers-reduced-motion: reduce)');
    let visible = false;
    let listening = false;
    let frame = 0;
    const draw = () => {
      frame = 0;
      const bounds = node.getBoundingClientRect();
      const progress = Math.min(
        1,
        Math.max(0, (innerHeight - bounds.top) / (innerHeight + bounds.height)),
      );
      node.style.setProperty('--assembly-progress', progress.toFixed(4));
    };
    const schedule = () => {
      if (!frame && visible && !reduced.matches) frame = requestAnimationFrame(draw);
    };
    const stop = () => {
      window.removeEventListener('scroll', schedule);
      window.removeEventListener('resize', schedule);
      cancelAnimationFrame(frame);
      frame = 0;
      listening = false;
    };
    const sync = () => {
      if (!visible || reduced.matches) stop();
      else if (!listening) {
        window.addEventListener('scroll', schedule, { passive: true });
        window.addEventListener('resize', schedule);
        listening = true;
        schedule();
      }
      if (reduced.matches) node.style.setProperty('--assembly-progress', '0.3');
    };
    const observer = new IntersectionObserver(
      ([entry]) => {
        visible = Boolean(entry?.isIntersecting);
        sync();
      },
      { rootMargin: '100px' },
    );
    observer.observe(node);
    reduced.addEventListener('change', sync);
    return () => {
      observer.disconnect();
      reduced.removeEventListener('change', sync);
      stop();
    };
  }, []);
  return ref;
}
