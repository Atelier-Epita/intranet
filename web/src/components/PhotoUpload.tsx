import { useMutation } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { type StoredFile, type UploadOptions, uploadFile } from '../api/files';
import { ProblemAlert } from '../app/ProblemAlert';
import { CameraCapture } from './CameraCapture';

export interface PhotoUploadProps extends UploadOptions {
  label: string;
  onUploaded: (file: StoredFile) => void;
  disabled?: boolean;
}

/** Captures or picks photos and uploads each one to the files service under `owner`. */
export function PhotoUpload({ label, onUploaded, disabled, ...options }: PhotoUploadProps) {
  const { t } = useTranslation();
  const mutation = useMutation({
    mutationFn: (file: File) => uploadFile(file, options),
    onSuccess: (stored) => onUploaded(stored),
  });
  return (
    <div>
      <CameraCapture
        label={label}
        multiple
        disabled={disabled || mutation.isPending}
        onCapture={(file) => mutation.mutate(file)}
      />
      {mutation.isPending && <p role="status">{t('photos.uploading')}</p>}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </div>
  );
}
