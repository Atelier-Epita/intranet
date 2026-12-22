import { type RefObject, useEffect, useRef, useState } from 'react';
import { createQrDetector } from './qrDetector';
import { useCamera } from './useCamera';

const SCAN_INTERVAL_MS = 250;
const REPEAT_DELAY_MS = 2500;

/**
 * Streams the camera into `videoRef` while `active` and hands over each QR text it sees; a text
 * staying in view is repeated only after a pause. Returns the state of the camera; a new
 * `attempt` asks for it again.
 */
export function useQrScan(
  videoRef: RefObject<HTMLVideoElement | null>,
  active: boolean,
  onText: (text: string) => void,
  attempt = 0,
) {
  const state = useCamera(videoRef, active, attempt);
  const onTextRef = useRef(onText);
  onTextRef.current = onText;
  const [detect] = useState(createQrDetector);

  useEffect(() => {
    if (!active || state !== 'live') return;
    const seen = new Map<string, number>();
    let busy = false;
    let stopped = false;
    const timer = setInterval(async () => {
      const video = videoRef.current;
      if (busy || !video) return;
      busy = true;
      try {
        for (const text of await detect(video)) {
          const now = Date.now();
          if (stopped || now - (seen.get(text) ?? 0) <= REPEAT_DELAY_MS) continue;
          seen.set(text, now);
          onTextRef.current(text);
        }
      } catch {
        // Unreadable frame: try again on the next tick.
      } finally {
        busy = false;
      }
    }, SCAN_INTERVAL_MS);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [active, state, detect, videoRef]);

  return state;
}
