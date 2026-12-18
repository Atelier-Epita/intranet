import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Sheet } from '../../api/borrowingTypes';
import { FileButton } from '../../components/FileButton';
import { PhotoGallery } from '../../components/PhotoGallery';
import { Timeline } from '../../components/Timeline';
import { formatDateTime } from '../../lib/dates';

interface Entry {
  at: string;
  key: string;
  label: string;
  body?: ReactNode;
}

/** Chronological history of a sheet with its signed PDF, checkout and return photos. */
export function SheetTimeline({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const names = new Map(sheet.lines.map((l) => [l.item_id, l.name]));
  const entries: Entry[] = [
    { at: sheet.created_at, key: 'created', label: t('borrowing.timeline.created') },
  ];
  if (sheet.signing) {
    entries.push({
      at: sheet.signing.requested_at,
      key: 'signing',
      label: t('borrowing.timeline.signing'),
    });
  }
  if (sheet.submitted_at) {
    const sig = sheet.signature;
    entries.push({
      at: sig?.signed_at ?? sheet.submitted_at,
      key: 'submitted',
      label: t('borrowing.timeline.submitted', { name: sig?.signer_name ?? '' }),
      body: sig && (
        <div className="flex flex-wrap gap-2">
          <FileButton id={sig.file_id} label={t('borrowing.sign.signedPdf')} />
          {sig.certificate_file_id && (
            <FileButton id={sig.certificate_file_id} label={t('borrowing.sign.certificate')} />
          )}
        </div>
      ),
    });
  }
  if (sheet.approved_at) {
    entries.push({
      at: sheet.approved_at,
      key: 'approved',
      label: t('borrowing.timeline.approved'),
      body:
        sheet.status !== 'draft' && sheet.checkout_photo_ids.length > 0 ? (
          <PhotoGallery
            fileIds={sheet.checkout_photo_ids}
            alt={t('borrowing.photos.checkoutAlt')}
          />
        ) : undefined,
    });
  }
  for (const r of sheet.returns ?? []) {
    entries.push({
      at: r.at,
      key: `return-${r.id}`,
      label: t('borrowing.timeline.returned', {
        items: r.item_ids.map((id) => names.get(id) ?? id).join(', '),
      }),
      body:
        r.condition_note || r.photo_ids.length > 0 ? (
          <>
            {r.condition_note && <p>{r.condition_note}</p>}
            {r.photo_ids.length > 0 && (
              <PhotoGallery fileIds={r.photo_ids} alt={t('borrowing.photos.returnAlt')} />
            )}
          </>
        ) : undefined,
    });
  }
  if (sheet.returned_at) {
    entries.push({ at: sheet.returned_at, key: 'closed', label: t('borrowing.timeline.closed') });
  }
  if (sheet.cancelled_at) {
    entries.push({
      at: sheet.cancelled_at,
      key: 'cancelled',
      label: t('borrowing.timeline.cancelled'),
    });
  }
  for (const kind of ['due_soon_at', 'overdue_at'] as const) {
    const at = sheet.reminders?.[kind];
    if (at) entries.push({ at, key: kind, label: t(`borrowing.timeline.${kind}`) });
  }
  entries.sort((a, b) => a.at.localeCompare(b.at));

  return (
    <Timeline
      label={t('borrowing.timeline.title')}
      entries={entries.map((e) => ({
        key: e.key,
        at: e.at,
        date: formatDateTime(e.at, i18n.language),
        title: e.label,
        body: e.body,
      }))}
    />
  );
}
