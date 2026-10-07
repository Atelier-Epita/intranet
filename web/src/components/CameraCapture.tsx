import { useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { captureFrame, hasLiveCamera } from '../lib/camera';
import { useCamera } from '../lib/useCamera';
import styles from './Camera.module.css';

export interface CameraCaptureProps {
  /** Label of the file input (e.g. "Photo de la pièce d'identité"). */
  label: string;
  onCapture: (file: File) => void;
  disabled?: boolean;
  /** Allows picking several files at once from the file input. */
  multiple?: boolean;
}

/**
 * Photo capture: live camera when the browser allows it, and always a file input with
 * `capture="environment"` so a refused permission never blocks the flow.
 */
export function CameraCapture({ label, onCapture, disabled, multiple }: CameraCaptureProps) {
  const { t } = useTranslation();
  const id = useId();
  const videoRef = useRef<HTMLVideoElement>(null);
  const [open, setOpen] = useState(false);
  const state = useCamera(videoRef, open);
  const live = hasLiveCamera();

  async function shoot() {
    const video = videoRef.current;
    if (!video) return;
    try {
      onCapture(await captureFrame(video));
      setOpen(false);
    } catch {
      setOpen(false);
    }
  }

  return (
    <div className={styles.capture}>
      {open && (
        <div className={styles.viewer}>
          <video
            ref={videoRef}
            className={styles.video}
            playsInline
            muted
            aria-label={t('camera.preview')}
          />
          {state === 'starting' && <p role="status">{t('camera.starting')}</p>}
          {(state === 'denied' || state === 'unavailable') && (
            <p className="warning" role="status">
              {t(`camera.${state}`)}
            </p>
          )}
          <div className="actions">
            <button
              type="button"
              className="button button-primary"
              disabled={state !== 'live'}
              onClick={shoot}
            >
              {t('camera.shoot')}
            </button>
            <button type="button" className="button" onClick={() => setOpen(false)}>
              {t('camera.close')}
            </button>
          </div>
        </div>
      )}
      <div className="actions">
        {live && !open && (
          <button
            type="button"
            className="button button-primary"
            disabled={disabled}
            onClick={() => setOpen(true)}
          >
            {t('camera.open')}
          </button>
        )}
        <label htmlFor={id} className="button">
          {label}
        </label>
        <input
          id={id}
          type="file"
          accept="image/*"
          capture="environment"
          className="visually-hidden"
          multiple={multiple}
          disabled={disabled}
          onChange={(e) => {
            for (const file of e.target.files ?? []) onCapture(file);
            e.target.value = '';
          }}
        />
      </div>
    </div>
  );
}
