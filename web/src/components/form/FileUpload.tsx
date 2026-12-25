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
            'bg-primary ring-secondary flex flex-col items-center gap-3 rounded-xl px-6 py-4 text-center ring-1 ring-inset',
            isDropTarget && 'bg-brand-primary ring-brand ring-2',
            error && 'ring-error_subtle',
            isDisabled && 'opacity-50',
          )
        }
      >
        <FeaturedIcon icon={UploadCloud02} color="gray" theme="modern" size="md" />
        <div className="text-sm">
          <AriaFileTrigger
            acceptedFileTypes={accept}
            onSelect={(files) => onChange(files?.[0] ?? null)}
          >
            <button
              type="button"
              disabled={isDisabled}
              className="text-brand-secondary outline-focus-ring cursor-pointer font-semibold underline-offset-4 hover:underline focus-visible:outline-2"
            >
              {t('ui.upload.browse')}
            </button>
          </AriaFileTrigger>
          <p className="text-tertiary">{t('ui.upload.drop')}</p>
        </div>
      </AriaDropZone>
      {value && (
        <div className="bg-primary ring-secondary flex items-center gap-3 rounded-xl p-3 ring-1">
          <File04 className="text-fg-quaternary size-5 shrink-0" aria-hidden="true" />
          <p className="text-secondary min-w-0 flex-1 truncate text-sm">
            {t('ui.upload.selected', { name: value.name })}
          </p>
          <button
            type="button"
            className="touch-target text-fg-quaternary hover:bg-primary_hover relative inline-flex size-8 cursor-pointer items-center justify-center rounded-md"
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
