import { type RefObject, useEffect, useState } from 'react';
import { openCamera, stopStream } from './camera';

export type CameraState = 'idle' | 'starting' | 'live' | 'denied' | 'unavailable';

/**
 * Streams the camera into `videoRef` while `active`. Refusals and missing devices only
 * change the returned state (`denied` / `unavailable`): callers then offer a file input.
 */
export function useCamera(videoRef: RefObject<HTMLVideoElement | null>, active: boolean) {
  const [state, setState] = useState<CameraState>('idle');

  useEffect(() => {
    if (!active) {
      setState('idle');
      return;
    }
    let stream: MediaStream | null = null;
    let cancelled = false;
    setState('starting');
    openCamera()
      .then(async (s) => {
        if (cancelled) {
          stopStream(s);
          return;
        }
        stream = s;
        const video = videoRef.current;
        if (video) {
          video.srcObject = s;
          await video.play?.()?.catch(() => {});
        }
        setState('live');
      })
      .catch((err: unknown) => {
        if (cancelled) return;
        const name = err instanceof Error || err instanceof DOMException ? err.name : '';
        setState(name === 'NotAllowedError' || name === 'SecurityError' ? 'denied' : 'unavailable');
      });
    return () => {
      cancelled = true;
      stopStream(stream);
    };
  }, [active, videoRef]);

  return state;
}
