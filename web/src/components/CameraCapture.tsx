import { Button } from '@ui/base/buttons/button';
import { Camera01, ImagePlus } from '@untitledui/icons';
import { type ReactNode, type RefObject, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { captureFrame, hasLiveCamera } from '../lib/camera';
import { useCamera } from '../lib/useCamera';
import { FilePickButton } from './FilePickButton';

export interface CameraCaptureProps {
  /** Label of the file input (e.g. "Photo de la pièce d'identité"). */
  label: string;
  onCapture: (file: File) => void;
  disabled?: boolean;
  /** Allows picking several files at once from the file input. */
  multiple?: boolean;
}

/** Live camera viewer: `<video>` preview, state messages and the given actions. */
export function CameraViewer({
  videoRef,
  message,
  tone = 'info',
  children,
}: {
  videoRef: RefObject<HTMLVideoElement | null>;
  message?: string;
  tone?: 'info' | 'warning';
  children: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-3 rounded-xl bg-secondary p-3 ring-1 ring-secondary" data-ui>
      <video
        ref={videoRef}
        className="aspect-video max-h-[60vh] w-full rounded-lg bg-black object-contain"
        playsInline
        muted
        aria-label={t('camera.preview')}
      />
      {message && (
        <p
          role="status"
          aria-live="polite"
          className={tone === 'warning' ? 'text-sm text-warning-primary' : 'text-sm text-tertiary'}
        >
          {message}
        </p>
      )}
      <div className="action-grid flex flex-wrap gap-2">{children}</div>
    </div>
  );
}

/**
 * Photo capture: live camera when the browser allows it, and always a file input with
 * `capture="environment"` so a refused permission never blocks the flow.
 */
export function CameraCapture({ label, onCapture, disabled, multiple }: CameraCaptureProps) {
  const { t } = useTranslation();
  const videoRef = useRef<HTMLVideoElement>(null);
  const [open, setOpen] = useState(false);
  const state = useCamera(videoRef, open);
  const live = hasLiveCamera();

  async function shoot() {
    const video = videoRef.current;
    if (!video) return;
    try {
      onCapture(await captureFrame(video));
    } catch {
      // Capture failed: the file input stays available.
    } finally {
      setOpen(false);
    }
  }

  const failed = state === 'denied' || state === 'unavailable';
  let message: string | undefined;
  if (state === 'starting') message = t('camera.starting');
  else if (failed) message = t(`camera.${state}`);

  return (
    <div className="flex min-w-0 flex-col gap-3" data-ui>
      {open && (
        <CameraViewer videoRef={videoRef} message={message} tone={failed ? 'warning' : 'info'}>
          <Button size="sm" isDisabled={state !== 'live'} onPress={shoot}>
            {t('camera.shoot')}
          </Button>
          <Button size="sm" color="secondary" onPress={() => setOpen(false)}>
            {t('camera.close')}
          </Button>
        </CameraViewer>
      )}
      <div className="action-grid photo-actions flex flex-wrap items-center gap-2">
        {live && !open && (
          <Button
            size="sm"
            iconLeading={Camera01}
            isDisabled={disabled}
            onPress={() => setOpen(true)}
          >
            {t('camera.open')}
          </Button>
        )}
        <FilePickButton
          label={label}
          icon={ImagePlus}
          capture="environment"
          multiple={multiple}
          disabled={disabled}
          onFiles={(files) => {
            for (const file of files) onCapture(file);
          }}
        />
      </div>
    </div>
  );
}
