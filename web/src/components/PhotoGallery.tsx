import { cx } from '@ui/utils/cx';
import { ImageX, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { fileUrl } from '../api/files';
import { useThumbnail } from '../lib/useThumbnail';

const THUMB =
  'block aspect-square w-full rounded-lg bg-secondary object-cover ring-1 ring-secondary';

/** Thumbnail of a stored image through a short-lived presigned URL; opens the original. */
export function FileImage({
  fileId,
  alt,
  className,
}: {
  fileId: string;
  alt: string;
  className?: string;
}) {
  const { t } = useTranslation();
  const thumb = useThumbnail(fileId);

  async function openOriginal() {
    try {
      const { url } = await fileUrl(fileId, 'original');
      window.open(url, '_blank', 'noopener');
    } catch {
      // The thumbnail stays visible; nothing else to do.
    }
  }

  if (thumb.isError) {
    return (
      <span
        className={cx(
          THUMB,
          'text-tertiary flex flex-col items-center justify-center gap-1 p-2 text-center text-xs',
          className,
        )}
      >
        <ImageX className="text-fg-quaternary size-5" aria-hidden="true" />
        {t('photos.unavailable')}
      </span>
    );
  }
  if (!thumb.data)
    return <span className={cx(THUMB, 'animate-pulse', className)} aria-busy="true" />;
  return (
    <button
      type="button"
      className={cx(
        'outline-focus-ring block w-full cursor-zoom-in rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2',
        className,
      )}
      onClick={openOriginal}
      title={t('photos.open')}
    >
      <img className={THUMB} src={thumb.data.url} alt={alt} loading="lazy" />
    </button>
  );
}

export interface PhotoGalleryProps {
  fileIds: readonly string[];
  /** Base alternative text; the position is appended. */
  alt: string;
  onRemove?: (fileId: string) => void;
}

/** Grid of stored photos (never more than the given IDs; thumbnails only). */
export function PhotoGallery({ fileIds, alt, onRemove }: PhotoGalleryProps) {
  const { t } = useTranslation();
  if (fileIds.length === 0) return <p className="text-tertiary text-sm">{t('photos.none')}</p>;
  return (
    <ul className="grid grid-cols-[repeat(auto-fill,minmax(6.5rem,1fr))] gap-3" data-ui>
      {fileIds.map((id, i) => {
        const label = t('photos.alt', { label: alt, index: i + 1 });
        return (
          <li key={id} className="relative min-w-0">
            <FileImage fileId={id} alt={label} />
            {onRemove && (
              <button
                type="button"
                className="touch-target bg-primary/90 text-fg-secondary ring-secondary hover:text-fg-error-primary focus-visible:outline-focus-ring absolute top-1.5 right-1.5 inline-flex size-8 cursor-pointer items-center justify-center rounded-full shadow-sm ring-1 focus-visible:outline-2"
                aria-label={t('photos.removeOne', { label })}
                title={t('photos.removeOne', { label })}
                onClick={() => onRemove(id)}
              >
                <Trash01 className="size-4" aria-hidden="true" />
              </button>
            )}
          </li>
        );
      })}
    </ul>
  );
}
