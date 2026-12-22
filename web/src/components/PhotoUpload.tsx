import { useMutation } from '@tanstack/react-query';
import { cx } from '@ui/utils/cx';
import { DropZone } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { type StoredFile, type UploadOptions, uploadFile } from '../api/files';
import { ProblemAlert } from '../app/ProblemAlert';
import { CameraCapture } from './CameraCapture';

export interface PhotoUploadProps extends UploadOptions {
  label: string;
  onUploaded: (file: StoredFile) => void;
  disabled?: boolean;
}

/**
 * Captures (live camera), picks or drops photos and uploads each one to the files service
 * under `owner`.
 */
export function PhotoUpload({ label, onUploaded, disabled, ...options }: PhotoUploadProps) {
  const { t } = useTranslation();
  const mutation = useMutation({
    mutationFn: (file: File) => uploadFile(file, options),
    onSuccess: (stored) => onUploaded(stored),
  });
  const busy = disabled || mutation.isPending;
  return (
    <div className="flex flex-col gap-2" data-ui>
      <DropZone
        aria-label={t('photos.dropZone')}
        isDisabled={busy}
        onDrop={async (e) => {
          for (const item of e.items) {
            if (item.kind === 'file' && item.type.startsWith('image/')) {
              mutation.mutate(await item.getFile());
            }
          }
        }}
        className={({ isDropTarget }) =>
          cx(
            // Nothing to drop on a phone: no frame around the buttons.
            'rounded-xl border border-secondary border-dashed p-3 max-sm:border-0 max-sm:p-0',
            isDropTarget && 'border-brand bg-brand-primary',
          )
        }
      >
        <CameraCapture
          label={label}
          multiple
          disabled={busy}
          onCapture={(file) => mutation.mutate(file)}
        />
        <p className="mt-2 text-tertiary text-xs max-sm:hidden">{t('photos.drop')}</p>
      </DropZone>
      {mutation.isPending && (
        <p role="status" className="text-sm text-tertiary">
          {t('photos.uploading')}
        </p>
      )}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </div>
  );
}
