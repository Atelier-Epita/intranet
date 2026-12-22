import { type RefObject, useEffect, useRef, useState } from 'react';
import { createQrDetector, type QrCode, type QrSource } from './qrDetector';
import { useCamera } from './useCamera';

const SCAN_INTERVAL_MS = 250;
const REPEAT_DELAY_MS = 2500;

export interface QrScanOptions {
  /** Changing it asks for the camera again after a refusal. */
  attempt?: number;
  /** Stops reading, the camera staying on. */
  paused?: boolean;
}

/** Copies the current frame, so that a code and the picture it was read in always match. */
function grab(video: HTMLVideoElement, canvas: HTMLCanvasElement): QrSource {
  const context = video.videoWidth ? canvas.getContext('2d') : null;
  if (!context) return video;
  canvas.width = video.videoWidth;
  canvas.height = video.videoHeight;
  context.drawImage(video, 0, 0);
  return canvas;
}

/** Distance of a code to the middle of the frame: the one aimed at comes first. */
function offCentre({ corners }: QrCode, frame: QrSource): number {
  if (corners.length === 0) return 0;
  const x = corners.reduce((sum, p) => sum + p.x, 0) / corners.length;
  const y = corners.reduce((sum, p) => sum + p.y, 0) / corners.length;
  return Math.hypot(x - frame.width / 2, y - frame.height / 2);
}

/**
 * Streams the camera into `videoRef` while `active` and hands over each QR code it sees with the
 * frame showing it (reused for the next one: copy it to keep it). A code staying in view is
 * repeated only after a delay, also after a pause. Returns the state of the camera.
 */
export function useQrScan(
  videoRef: RefObject<HTMLVideoElement | null>,
  active: boolean,
  onCode: (code: QrCode, frame: QrSource) => void,
  { attempt = 0, paused = false }: QrScanOptions = {},
) {
  const state = useCamera(videoRef, active, attempt);
  const onCodeRef = useRef(onCode);
  onCodeRef.current = onCode;
  const lastRef = useRef<string>(undefined);
  const [detect] = useState(createQrDetector);

  useEffect(() => {
    if (!active || paused || state !== 'live') return;
    const seen = new Map<string, number>();
    // Back from a pause: leaves time to aim at another code.
    if (lastRef.current) seen.set(lastRef.current, Date.now());
    const canvas = document.createElement('canvas');
    let busy = false;
    let stopped = false;
    const timer = setInterval(async () => {
      const video = videoRef.current;
      if (busy || !video) return;
      busy = true;
      try {
        const frame = grab(video, canvas);
        const codes = await detect(frame);
        for (const code of codes.sort((a, b) => offCentre(a, frame) - offCentre(b, frame))) {
          const now = Date.now();
          if (stopped || now - (seen.get(code.text) ?? 0) <= REPEAT_DELAY_MS) continue;
          seen.set(code.text, now);
          lastRef.current = code.text;
          onCodeRef.current(code, frame);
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
  }, [active, paused, state, detect, videoRef]);

  return state;
}
