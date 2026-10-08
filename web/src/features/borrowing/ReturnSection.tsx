import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { returnItems } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { resolveCode } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { PhotoGallery } from '../../components/PhotoGallery';
import { QrScanner } from '../../components/QrScanner';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { DetectionList, usePhotoDetection } from './CheckoutPhotos';
import { borrowingKeys, openLines } from './queries';
import { useAddedItem } from './useAddedItem';

export interface ReturnSectionProps {
  sheet: Sheet;
  added?: string;
  onAdded?: () => void;
}

/** Return (partial allowed): tick items (manually, by scan or from photos), photos, note. */
export function ReturnSection({ sheet, added, onAdded }: ReturnSectionProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const lines = openLines(sheet);
  const [ticked, setTicked] = useState<Set<string>>(new Set());
  const [photos, setPhotos] = useState<string[]>([]);
  const [note, setNote] = useState('');
  const [notice, setNotice] = useState<string>();
  const { upload, detect } = usePhotoDetection(sheet, 'return', (fileId) =>
    setPhotos((list) => [...list, fileId]),
  );
  const mutation = useMutation({
    mutationFn: () =>
      returnItems(sheet.id, {
        item_ids: [...ticked],
        photo_ids: photos,
        condition_note: note.trim() || undefined,
      }),
    onSuccess: (next) => {
      setTicked(new Set());
      setPhotos([]);
      setNote('');
      if (next.status === 'returned') clearBorrowingContext();
      client.setQueryData(borrowingKeys.sheet(sheet.id), next);
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
    },
  });

  useEffect(() => {
    setBorrowingContext(`/app/borrowing/${sheet.id}`);
  }, [sheet.id]);

  const tick = (itemId: string, on = true) =>
    setTicked((cur) => {
      const next = new Set(cur);
      if (on) next.add(itemId);
      else next.delete(itemId);
      return next;
    });

  useAddedItem(
    added,
    (itemId) => {
      if (lines.some((l) => l.item_id === itemId)) tick(itemId);
    },
    onAdded,
  );

  async function onCode(code: string) {
    try {
      const item = await resolveCode(code);
      const line = lines.find((l) => l.item_id === item.id);
      if (line) tick(line.item_id);
      setNotice(
        line
          ? t('borrowing.return.ticked', { name: item.name })
          : t('borrowing.return.notOnSheet', { name: item.name }),
      );
    } catch {
      setNotice(t('borrowing.return.unknownCode', { code }));
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (ticked.size > 0) mutation.mutate();
  }

  return (
    <form className="section" onSubmit={onSubmit} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('borrowing.return.title')}</h2>
      <QrScanner onCode={onCode} onPhoto={(file) => upload.mutate(file)} />
      {notice && (
        <p role="status" aria-live="polite">
          {notice}
        </p>
      )}
      <fieldset>
        <legend>{t('borrowing.return.which')}</legend>
        {lines.map((line) => (
          <label key={line.item_id} className="choice">
            <input
              type="checkbox"
              checked={ticked.has(line.item_id)}
              onChange={(e) => tick(line.item_id, e.target.checked)}
            />{' '}
            {line.name} {line.short_code && <code className="muted">{line.short_code}</code>}
          </label>
        ))}
        <button
          type="button"
          className="button button-small"
          onClick={() => setTicked(new Set(lines.map((l) => l.item_id)))}
        >
          {t('borrowing.return.all')}
        </button>
      </fieldset>
      <h3>{t('borrowing.photos.return')}</h3>
      <PhotoGallery
        fileIds={photos}
        alt={t('borrowing.photos.returnAlt')}
        onRemove={(f) => setPhotos(photos.filter((p) => p !== f))}
      />
      <CameraCapture
        label={t('borrowing.photos.add')}
        multiple
        disabled={upload.isPending || photos.length >= 20}
        onCapture={(file) => upload.mutate(file)}
      />
      {(upload.isPending || detect.isPending) && (
        <p role="status">{t('borrowing.photos.processing')}</p>
      )}
      {detect.data && (
        <DetectionList
          detection={detect.data}
          actionable={(s) => s.on_sheet && !s.returned && !ticked.has(s.item_id)}
          actionLabel={t('borrowing.return.tick')}
          onAction={(s) => tick(s.item_id)}
        />
      )}
      {upload.isError && <ProblemAlert error={upload.error} />}
      {detect.isError && <ProblemAlert error={detect.error} />}
      <div className="field">
        <label htmlFor={`${id}-note`}>{t('borrowing.return.note')}</label>
        <textarea
          id={`${id}-note`}
          className="input"
          maxLength={1000}
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
      </div>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <button
        type="submit"
        className="button button-primary"
        disabled={ticked.size === 0 || mutation.isPending}
      >
        {t('borrowing.return.submit', { count: ticked.size })}
      </button>
    </form>
  );
}
