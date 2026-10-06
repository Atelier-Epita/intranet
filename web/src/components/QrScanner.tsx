import { useEffect, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { codeFromQr, createQrDetector, hasLiveCamera } from '../lib/camera';
import { useCamera } from '../lib/useCamera';
import styles from './Camera.module.css';

const SCAN_INTERVAL_MS = 400;
const REPEAT_DELAY_MS = 2500;

export interface QrScannerProps {
  /** Called with each new label short code read by the live scanner. */
  onCode: (code: string) => void;
  /** Fallback without live detection: a photo to analyse server-side. */
  onPhoto?: (file: File) => void;
  disabled?: boolean;
}

/**
 * Live QR label scanner (Barcode Detection API + camera). Browsers without the API, or a
 * refused camera, fall back to a photo handed to `onPhoto` for server-side detection.
 */
export function QrScanner({ onCode, onPhoto, disabled }: QrScannerProps) {
  const { t } = useTranslation();
  const id = useId();
  const videoRef = useRef<HTMLVideoElement>(null);
  const [open, setOpen] = useState(false);
  const [last, setLast] = useState<string>();
  const state = useCamera(videoRef, open);
  const [detector] = useState(() => (hasLiveCamera() ? createQrDetector() : undefined));
  const onCodeRef = useRef(onCode);
  onCodeRef.current = onCode;

  useEffect(() => {
    if (!open || state !== 'live' || !detector) return;
    const seen = new Map<string, number>();
    let busy = false;
    const timer = setInterval(async () => {
      const video = videoRef.current;
      if (busy || !video) return;
      busy = true;
      try {
        for (const barcode of await detector.detect(video)) {
          const code = codeFromQr(barcode.rawValue);
          const now = Date.now();
          if (code && now - (seen.get(code) ?? 0) > REPEAT_DELAY_MS) {
            seen.set(code, now);
            setLast(code);
            onCodeRef.current(code);
          }
        }
      } catch {
        // Frame not ready yet: try again on the next tick.
      } finally {
        busy = false;
      }
    }, SCAN_INTERVAL_MS);
    return () => clearInterval(timer);
  }, [open, state, detector]);

  const failed = state === 'denied' || state === 'unavailable';
  return (
    <div className={styles.capture}>
      {detector && !open && (
        <button
          type="button"
          className="button button-primary"
          disabled={disabled}
          onClick={() => setOpen(true)}
        >
          {t('camera.scan')}
        </button>
      )}
      {open && (
        <div className={styles.viewer}>
          <video
            ref={videoRef}
            className={styles.video}
            playsInline
            muted
            aria-label={t('camera.preview')}
          />
          <p role="status" aria-live="polite">
            {failed
              ? t(`camera.${state}`)
              : last
                ? t('camera.scanned', { code: last })
                : t('camera.scanHint')}
          </p>
          <button type="button" className="button" onClick={() => setOpen(false)}>
            {t('camera.done')}
          </button>
        </div>
      )}
      {!detector && <p className="muted hint">{t('camera.noLiveScan')}</p>}
      {onPhoto && (!detector || failed) && (
        <div>
          <label htmlFor={id} className="button">
            {t('camera.scanPhoto')}
          </label>
          <input
            id={id}
            type="file"
            accept="image/*"
            capture="environment"
            className="visually-hidden"
            disabled={disabled}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) onPhoto(file);
              e.target.value = '';
            }}
          />
        </div>
      )}
    </div>
  );
}
