import { Button } from '@ui/base/buttons/button';
import { Camera01, ImagePlus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { hasLiveCamera } from '../lib/camera';
import { FilePickButton } from './FilePickButton';
import { PhotoCamera } from './PhotoCamera';

export interface CameraCaptureProps {
  /** Label of the file input (e.g. "Choisir une photo de la pièce"). */
  label: string;
  onCapture: (file: File) => void;
  disabled?: boolean;
  /** Allows picking several files at once from the file input. */
  multiple?: boolean;
}

/**
 * Photo capture: taken with the full-screen camera of the page, or chosen among the files. The
 * camera app of the phone is only used when the page has no camera or was refused it, so nobody is
 * ever blocked.
 */
export function CameraCapture({ label, onCapture, disabled, multiple }: CameraCaptureProps) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const [live] = useState(hasLiveCamera);

  function onFiles(files: File[]) {
    for (const file of files) onCapture(file);
  }

  return (
    <div className="min-w-0" data-ui>
      <div className="action-grid photo-actions flex flex-wrap items-center gap-2">
        {live ? (
          <Button
            size="sm"
            iconLeading={Camera01}
            isDisabled={disabled}
            onPress={() => setOpen(true)}
          >
            {t('camera.open')}
          </Button>
        ) : (
          <FilePickButton
            label={t('camera.open')}
            icon={Camera01}
            capture="environment"
            color="primary"
            disabled={disabled}
            onFiles={onFiles}
          />
        )}
        <FilePickButton
          label={label}
          icon={ImagePlus}
          multiple={multiple}
          disabled={disabled}
          onFiles={onFiles}
        />
      </div>
      {open && (
        <PhotoCamera
          pickLabel={label}
          multiple={multiple}
          onFiles={onFiles}
          onClose={() => setOpen(false)}
        />
      )}
    </div>
  );
}
