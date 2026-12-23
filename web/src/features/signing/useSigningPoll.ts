import { useEffect, useRef } from 'react';

/** Delay between two reads while someone signs on another device. */
const POLL_MS = 4000;

/** Calls `poll` regularly while the page is visible, until the component unmounts. */
export function useSigningPoll(poll: () => void) {
  const latest = useRef(poll);
  latest.current = poll;
  useEffect(() => {
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') latest.current();
    }, POLL_MS);
    return () => window.clearInterval(timer);
  }, []);
}
