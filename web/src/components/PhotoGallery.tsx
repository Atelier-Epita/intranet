import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { fileUrl } from '../api/files';
import styles from './Camera.module.css';

const URL_STALE_MS = 60_000;

/** Thumbnail of a stored image through a short-lived presigned URL; opens the original. */
export function FileImage({ fileId, alt }: { fileId: string; alt: string }) {
  const { t } = useTranslation();
  const thumb = useQuery({
    queryKey: ['files', 'url', fileId, 'thumb'],
    queryFn: ({ signal }) => fileUrl(fileId, 'thumb', signal),
    staleTime: URL_STALE_MS,
  });

  async function openOriginal() {
    try {
      const { url } = await fileUrl(fileId, 'original');
      window.open(url, '_blank', 'noopener');
    } catch {
      // The thumbnail stays visible; nothing else to do.
    }
  }

  if (thumb.isError) return <span className="muted hint">{t('photos.unavailable')}</span>;
  if (!thumb.data) return <span className={styles.thumb} aria-busy="true" />;
  return (
    <button
      type="button"
      className={styles.thumbButton}
      onClick={openOriginal}
      title={t('photos.open')}
    >
      <img className={styles.thumb} src={thumb.data.url} alt={alt} loading="lazy" />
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
  if (fileIds.length === 0) return <p className="muted">{t('photos.none')}</p>;
  return (
    <ul className={styles.gallery}>
      {fileIds.map((id, i) => {
        const label = t('photos.alt', { label: alt, index: i + 1 });
        return (
          <li key={id}>
            <FileImage fileId={id} alt={label} />
            {onRemove && (
              <button
                type="button"
                className="button button-small"
                aria-label={t('photos.removeOne', { label })}
                onClick={() => onRemove(id)}
              >
                {t('common.remove')}
              </button>
            )}
          </li>
        );
      })}
    </ul>
  );
}
