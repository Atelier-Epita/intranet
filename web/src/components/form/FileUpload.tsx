import { Label } from '@ui/base/input/label';
import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import { cx } from '@ui/utils/cx';
import { File04, UploadCloud02, XClose } from '@untitledui/icons';
import { type ReactNode, useId } from 'react';
import { DropZone as AriaDropZone, FileTrigger as AriaFileTrigger } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { useErrorMessage } from './errors';

export interface FileUploadProps {
  label: string;
  /** Selected file (controlled). */
  value: File | null;
  onChange: (file: File | null) => void;
  /** MIME types / extensions, e.g. `['image/*', '.pdf']`. */
  accept?: string[];
  /** Hint under the drop zone (formats, size limit). */
  hint?: ReactNode;
  error?: string;
  isDisabled?: boolean;
  /** Opens the camera on phones (`capture` attribute). */
  capture?: 'user' | 'environment';
}

/** Drag-and-drop or click file picker (React Aria DropZone + FileTrigger, Untitled look). */
export function FileUpload({
  label,
  value,
  onChange,
  accept,
  hint,
  error,
  isDisabled,
  capture,
}: FileUploadProps) {
  const { t } = useTranslation();
  const message = useErrorMessage()(error);
  const labelId = useId();
  const accepts = (type: string) =>
    !accept ||
    accept.some((a) =>
      a.endsWith('/*') ? type.startsWith(a.slice(0, -1)) : a.startsWith('.') || a === type,
    );

  return (
    <div className="flex flex-col gap-1.5" data-ui>
      <Label id={labelId}>{label}</Label>
      <AriaDropZone
        aria-labelledby={labelId}
        isDisabled={isDisabled}
        onDrop={async (e) => {
          const item = e.items.find((i) => i.kind === 'file' && accepts(i.type));
          if (item?.kind === 'file') onChange(await item.getFile());
        }}
        className={({ isDropTarget }) =>
          cx(
            'flex flex-col items-center gap-3 rounded-xl bg-primary px-6 py-4 text-center ring-1 ring-secondary ring-inset',
            isDropTarget && 'bg-brand-primary ring-2 ring-brand',
            error && 'ring-error_subtle',
            isDisabled && 'opacity-50',
          )
        }
      >
        <FeaturedIcon icon={UploadCloud02} color="gray" theme="modern" size="md" />
        <div className="text-sm">
          <AriaFileTrigger
            acceptedFileTypes={accept}
            defaultCamera={capture}
            onSelect={(files) => onChange(files?.[0] ?? null)}
          >
            <button
              type="button"
              disabled={isDisabled}
              className="cursor-pointer font-semibold text-brand-secondary underline-offset-4 outline-focus-ring hover:underline focus-visible:outline-2"
            >
              {t('ui.upload.browse')}
            </button>
          </AriaFileTrigger>
          <p className="text-tertiary">{t('ui.upload.drop')}</p>
        </div>
      </AriaDropZone>
      {value && (
        <div className="flex items-center gap-3 rounded-xl bg-primary p-3 ring-1 ring-secondary">
          <File04 className="size-5 shrink-0 text-fg-quaternary" aria-hidden="true" />
          <p className="min-w-0 flex-1 truncate text-secondary text-sm">
            {t('ui.upload.selected', { name: value.name })}
          </p>
          <button
            type="button"
            className="touch-target relative inline-flex size-8 cursor-pointer items-center justify-center rounded-md text-fg-quaternary hover:bg-primary_hover"
            onClick={() => onChange(null)}
          >
            <XClose className="size-4" aria-hidden="true" />
            <span className="sr-only">{t('ui.upload.remove')}</span>
          </button>
        </div>
      )}
      {(message ?? hint) && (
        <p className={cx('text-sm', message ? 'text-error-primary' : 'text-tertiary')}>
          {message ?? hint}
        </p>
      )}
    </div>
  );
}
