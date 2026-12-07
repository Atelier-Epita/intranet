import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { returnItems } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { resolveCode } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { CheckboxField, TextAreaField } from '../../components/form/fields';
import { PhotoGallery } from '../../components/PhotoGallery';
import { QrScanner } from '../../components/QrScanner';
import { toast } from '../../components/toast';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { DetectionList, usePhotoDetection } from './CheckoutPhotos';
import { PanelSection } from './PanelSection';
import { borrowingKeys, openLines, sheetHref } from './queries';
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
      toast.success(t('borrowing.return.done'));
    },
  });

  useEffect(() => {
    setBorrowingContext(sheetHref(sheet.id));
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
    <PanelSection title={t('borrowing.return.title')}>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <QrScanner onCode={onCode} onPhoto={(file) => upload.mutate(file)} />
        {notice && (
          <p role="status" aria-live="polite" className="font-medium text-brand-secondary text-sm">
            {notice}
          </p>
        )}
        <fieldset className="flex flex-col gap-2 rounded-xl bg-secondary p-3 ring-1 ring-secondary">
          <legend className="sr-only">{t('borrowing.return.which')}</legend>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-semibold text-primary text-sm" aria-hidden="true">
              {t('borrowing.return.which')}
            </span>
            <Button
              size="sm"
              color="link-color"
              onPress={() => setTicked(new Set(lines.map((l) => l.item_id)))}
            >
              {t('borrowing.return.all')}
            </Button>
          </div>
          {lines.map((line) => (
            <CheckboxField
              key={line.item_id}
              label={line.short_code ? `${line.name} (${line.short_code})` : line.name}
              checked={ticked.has(line.item_id)}
              onChange={(on) => tick(line.item_id, on)}
            />
          ))}
        </fieldset>
        <h4 className="font-semibold text-primary text-sm">{t('borrowing.photos.return')}</h4>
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
          <p role="status" className="text-sm text-tertiary">
            {t('borrowing.photos.processing')}
          </p>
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
        <TextAreaField
          label={t('borrowing.return.note')}
          maxLength={1000}
          rows={3}
          value={note}
          onChange={setNote}
        />
        {mutation.isError && <ProblemAlert error={mutation.error} />}
        <Button
          type="submit"
          size="lg"
          // Phones: once something is ticked, the button follows the thumb.
          className={`max-sm:w-full sm:self-start ${ticked.size > 0 ? 'max-sm:sticky max-sm:bottom-0 max-sm:z-10 max-sm:shadow-lg' : ''}`}
          isDisabled={ticked.size === 0}
          isLoading={mutation.isPending}
        >
          {t('borrowing.return.submit', { count: ticked.size })}
        </Button>
      </form>
    </PanelSection>
  );
}
