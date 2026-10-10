import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { detectItems, sheetArn } from '../../api/borrowing';
import type { Detection, Sheet, Suggestion } from '../../api/borrowingTypes';
import { uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { PhotoGallery } from '../../components/PhotoGallery';
import { StatusBadge } from '../../components/StatusBadge';
import { PanelSection } from './PanelSection';
import { useSheetPatch } from './useSheetPatch';

const MAX_PHOTOS = 20;

/** Uploads sheet photos (owner = sheet ARN) and detects the label QR codes they show. */
export function usePhotoDetection(
  sheet: Sheet,
  purpose: 'checkout' | 'return',
  onStored: (fileId: string) => void,
) {
  const detect = useMutation({ mutationFn: (ids: string[]) => detectItems(sheet.id, ids) });
  const upload = useMutation({
    mutationFn: (file: File) => uploadFile(file, { owner: sheetArn(sheet), purpose }),
    // Hook-level callback: runs for every upload, even several started at once.
    onSuccess: (stored) => {
      onStored(stored.id);
      detect.mutate([stored.id]);
    },
  });
  return { upload, detect };
}

/** Checkout photo flow of a draft, shared by the item picker fallback and the photo section. */
export function useCheckoutFlow(sheet: Sheet) {
  const patch = useSheetPatch(sheet);
  const { upload, detect } = usePhotoDetection(sheet, 'checkout', (id) =>
    patch.mutate((cur) => ({ checkout_photo_ids: [...(cur.checkout_photo_ids ?? []), id] })),
  );
  return { patch, upload, detect, capture: (file: File) => upload.mutate(file) };
}

export type CheckoutFlow = ReturnType<typeof useCheckoutFlow>;

export interface DetectionListProps {
  detection: Detection;
  /** Suggestions that can be acted upon. */
  actionable: (s: Suggestion) => boolean;
  actionLabel: string;
  onAction: (s: Suggestion) => void;
}

/** Items suggested from the QR codes found in a photo (always editable manually). */
export function DetectionList({
  detection,
  actionable,
  actionLabel,
  onAction,
}: DetectionListProps) {
  const { t } = useTranslation();
  if (detection.suggestions.length === 0 && detection.unresolved.length === 0) {
    return (
      <p className="text-sm text-tertiary" role="status">
        {t('borrowing.detect.none')}
      </p>
    );
  }
  return (
    <div role="status" className="flex flex-col gap-2">
      <ul
        className="divide-y divide-secondary overflow-hidden rounded-xl ring-1 ring-secondary"
        aria-label={t('borrowing.detect.title')}
      >
        {detection.suggestions.map((s) => (
          <li
            key={`${s.image_index}-${s.item_id}`}
            className="flex flex-wrap items-center gap-2 px-3 py-2"
          >
            <span className="min-w-0 flex-1 text-sm">
              <span className="font-medium text-primary">{s.name}</span>{' '}
              {s.short_code && <code className="text-tertiary text-xs">{s.short_code}</code>}
            </span>
            {!s.available && !s.on_sheet && (
              <StatusBadge tone="error">{t('borrowing.detect.unavailable')}</StatusBadge>
            )}
            {s.on_sheet && <StatusBadge tone="gray">{t('borrowing.detect.onSheet')}</StatusBadge>}
            {actionable(s) && (
              <Button size="sm" color="secondary" onPress={() => onAction(s)}>
                {actionLabel}
              </Button>
            )}
          </li>
        ))}
      </ul>
      {detection.unresolved.length > 0 && (
        <p className="text-sm text-tertiary">
          {t('borrowing.detect.unresolved', { codes: detection.unresolved.join(', ') })}
        </p>
      )}
    </div>
  );
}

/** Checkout photos of a draft: capture, gallery, and items suggested from their QR codes. */
export function CheckoutPhotos({ sheet, flow }: { sheet: Sheet; flow: CheckoutFlow }) {
  const { t } = useTranslation();
  const { patch, upload, detect } = flow;
  const ids = sheet.checkout_photo_ids ?? [];

  return (
    <PanelSection title={t('borrowing.photos.checkout')}>
      <p className="text-sm text-tertiary">{t('borrowing.photos.checkoutHint')}</p>
      <PhotoGallery
        fileIds={ids}
        alt={t('borrowing.photos.checkoutAlt')}
        onRemove={(id) =>
          patch.mutate((cur) => ({
            checkout_photo_ids: (cur.checkout_photo_ids ?? []).filter((p) => p !== id),
          }))
        }
      />
      <CameraCapture
        label={t('borrowing.photos.add')}
        multiple
        disabled={upload.isPending || ids.length >= MAX_PHOTOS}
        onCapture={flow.capture}
      />
      {(upload.isPending || detect.isPending) && (
        <p role="status" className="text-sm text-tertiary">
          {t('borrowing.photos.processing')}
        </p>
      )}
      {detect.data && (
        <DetectionList
          detection={detect.data}
          actionable={(s) => s.available && !s.on_sheet}
          actionLabel={t('borrowing.items.add')}
          onAction={(s) =>
            patch.mutate((cur) => ({
              item_ids: [...new Set([...cur.lines.map((l) => l.item_id), s.item_id])],
            }))
          }
        />
      )}
      {[upload.error, detect.error, patch.error].map((err, i) =>
        // biome-ignore lint/suspicious/noArrayIndexKey: fixed list of three error slots
        err ? <ProblemAlert key={i} error={err} /> : null,
      )}
    </PanelSection>
  );
}
