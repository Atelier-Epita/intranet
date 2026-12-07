import { Button } from '@ui/base/buttons/button';
import { Camera01, QrCode01 } from '@untitledui/icons';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { codeFromQr, createQrDetector, hasLiveCamera } from '../lib/camera';
import { useCamera } from '../lib/useCamera';
import { CameraViewer } from './CameraCapture';
import { FilePickButton } from './FilePickButton';

const SCAN_INTERVAL_MS = 400;
const REPEAT_DELAY_MS = 2500;

export interface QrScannerProps {
  /** Called with each new label short code read by the live scanner. */
  onCode: (code: string) => void;
  /** Fallback without live detection: a photo to analyse server-side. */
  onPhoto?: (file: File) => void;
  disabled?: boolean;
  /** Replaces the "no live scan" message when no photo fallback is offered. */
  unsupportedHint?: string;
}

/**
 * Live QR label scanner (Barcode Detection API + camera). Browsers without the API, or a
 * refused camera, fall back to a photo handed to `onPhoto` for server-side detection.
 */
export function QrScanner({ onCode, onPhoto, disabled, unsupportedHint }: QrScannerProps) {
  const { t } = useTranslation();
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
  let message = t('camera.scanHint');
  if (failed) message = t(`camera.${state}`);
  else if (last) message = t('camera.scanned', { code: last });

  return (
    <div className="flex min-w-0 flex-col gap-3" data-ui>
      {detector && !open && (
        <Button
          size="md"
          iconLeading={QrCode01}
          isDisabled={disabled}
          className="self-start max-sm:w-full"
          onPress={() => setOpen(true)}
        >
          {t('camera.scan')}
        </Button>
      )}
      {open && (
        <CameraViewer videoRef={videoRef} message={message} tone={failed ? 'warning' : 'info'}>
          <Button size="sm" color="secondary" onPress={() => setOpen(false)}>
            {t('camera.done')}
          </Button>
        </CameraViewer>
      )}
      {!detector && (
        <p className="text-sm text-tertiary">{unsupportedHint ?? t('camera.noLiveScan')}</p>
      )}
      {onPhoto && (!detector || failed) && (
        <FilePickButton
          label={t('camera.scanPhoto')}
          icon={Camera01}
          capture="environment"
          disabled={disabled}
          className="self-start"
          onFiles={(files) => {
            if (files[0]) onPhoto(files[0]);
          }}
        />
      )}
    </div>
  );
}
