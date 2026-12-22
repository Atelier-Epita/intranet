import { Button } from '@ui/base/buttons/button';
import { Camera01, QrCode01 } from '@untitledui/icons';
import { useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { codeFromQr, hasLiveCamera } from '../lib/camera';
import { useQrScan } from '../lib/useQrScan';
import { CameraViewer } from './CameraCapture';
import { FilePickButton } from './FilePickButton';

export interface QrScannerProps {
  /** Called with each new label short code read by the live scanner. */
  onCode: (code: string) => void;
  /** Fallback without live detection: a photo to analyse server-side. */
  onPhoto?: (file: File) => void;
  disabled?: boolean;
}

/**
 * Live QR label scanner of the forms. Without a camera, or when it is refused, a photo is handed
 * to `onPhoto` for server-side detection.
 */
export function QrScanner({ onCode, onPhoto, disabled }: QrScannerProps) {
  const { t } = useTranslation();
  const videoRef = useRef<HTMLVideoElement>(null);
  const [open, setOpen] = useState(false);
  const [last, setLast] = useState<string>();
  const [live] = useState(hasLiveCamera);
  const state = useQrScan(videoRef, open, ({ text }) => {
    const code = codeFromQr(text);
    if (!code) return;
    setLast(code);
    onCode(code);
  });

  const failed = state === 'denied' || state === 'unavailable';
  let message = t('camera.scanHint');
  if (failed) message = t(`camera.${state}`);
  else if (last) message = t('camera.scanned', { code: last });

  return (
    <div className="flex min-w-0 flex-col gap-3" data-ui>
      {live && !open && (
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
      {!live && <p className="text-sm text-tertiary">{t('camera.noLiveScan')}</p>}
      {onPhoto && (!live || failed) && (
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
