import { Button } from '@ui/base/buttons/button';
import { Camera01 } from '@untitledui/icons';
import { useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { AppModal } from '../../components/overlay/AppModal';
import { captureFrame } from '../../lib/camera';
import { useCamera } from '../../lib/useCamera';

/** Live camera capture of a receipt; refusals keep the file picker of the form usable. */
export function ReceiptCameraModal({
  onCapture,
  onClose,
}: {
  onCapture: (file: File) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const videoRef = useRef<HTMLVideoElement>(null);
  const state = useCamera(videoRef, true);

  async function shoot() {
    const video = videoRef.current;
    if (!video) return;
    try {
      onCapture(await captureFrame(video, 'receipt.jpg'));
    } finally {
      onClose();
    }
  }

  return (
    <AppModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.expenses.cameraTitle')}
      size="md"
      footer={(close) => (
        <>
          <Button color="secondary" size="md" onPress={close}>
            {t('camera.close')}
          </Button>
          <Button size="md" iconLeading={Camera01} isDisabled={state !== 'live'} onPress={shoot}>
            {t('camera.shoot')}
          </Button>
        </>
      )}
    >
      <div className="flex flex-col gap-3">
        <video
          ref={videoRef}
          className="aspect-[3/4] max-h-[60vh] w-full rounded-xl bg-black object-cover"
          playsInline
          muted
          aria-label={t('camera.preview')}
        />
        {state === 'starting' && (
          <p role="status" className="text-sm text-tertiary">
            {t('camera.starting')}
          </p>
        )}
        {(state === 'denied' || state === 'unavailable') && (
          <p role="status" className="text-sm text-warning-primary">
            {t(`camera.${state}`)}
          </p>
        )}
      </div>
    </AppModal>
  );
}
