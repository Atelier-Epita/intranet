import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Sheet } from '../../api/borrowingTypes';
import { FileImage, PhotoGallery } from '../../components/PhotoGallery';
import { formatDateTime } from '../../lib/dates';

interface Entry {
  at: string;
  key: string;
  label: string;
  body?: ReactNode;
}

/** Chronological history of a sheet with its signature, checkout and return photos. */
export function SheetTimeline({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const names = new Map(sheet.lines.map((l) => [l.item_id, l.name]));
  const entries: Entry[] = [
    { at: sheet.created_at, key: 'created', label: t('borrowing.timeline.created') },
  ];
  if (sheet.submitted_at) {
    entries.push({
      at: sheet.submitted_at,
      key: 'submitted',
      label: t('borrowing.timeline.submitted', { name: sheet.signature?.signer_name ?? '' }),
      body: sheet.signature && (
        <div className="signature-thumb">
          <FileImage
            fileId={sheet.signature.file_id}
            alt={t('borrowing.timeline.signatureAlt', { name: sheet.signature.signer_name })}
          />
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
        sheet.status !== 'brouillon' && sheet.checkout_photo_ids.length > 0 ? (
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
      body: (
        <>
          {r.condition_note && <p>{r.condition_note}</p>}
          {r.photo_ids.length > 0 && (
            <PhotoGallery fileIds={r.photo_ids} alt={t('borrowing.photos.returnAlt')} />
          )}
        </>
      ),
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
    <section className="section" aria-labelledby="sheet-timeline">
      <h2 id="sheet-timeline">{t('borrowing.timeline.title')}</h2>
      <ol className="timeline">
        {entries.map((e) => (
          <li key={e.key}>
            <time dateTime={e.at} className="muted">
              {formatDateTime(e.at, i18n.language)}
            </time>
            <br />
            <strong>{e.label}</strong>
            {e.body}
          </li>
        ))}
      </ol>
    </section>
  );
}
