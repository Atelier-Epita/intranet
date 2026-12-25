import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Sheet } from '../../api/borrowingTypes';
import { useSession } from '../../app/SessionContext';
import { FileButton } from '../../components/FileButton';
import { PhotoGallery } from '../../components/PhotoGallery';
import { Timeline, type TimelineEntry } from '../../components/Timeline';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';

/** Chronological history of a sheet with its signed PDF, checkout and return photos. */
export function SheetTimeline({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const names = new Map(sheet.lines.map((l) => [l.item_id, l.name]));
  const entries: TimelineEntry[] = [];
  const add = (at: string | undefined, key: string, title: string, body?: ReactNode) => {
    if (at) entries.push({ at, key, date: formatDateTime(at, i18n.language), title, body });
  };
  const sig = sheet.signature;
  // The signed copies still name an erased borrower: the server then asks for this permission.
  const readable = !sheet.borrower.erased || can(Permissions.identityRead);
  add(sheet.created_at, 'created', t('borrowing.timeline.created'));
  add(sheet.signing?.requested_at, 'signing', t('borrowing.timeline.signing'));
  add(
    sheet.submitted_at && (sig?.signed_at ?? sheet.submitted_at),
    'submitted',
    t('borrowing.timeline.submitted', { name: sig?.signer_name ?? '' }),
    readable && sig?.file_id && (
      <div className="flex flex-wrap gap-2">
        <FileButton id={sig.file_id} label={t('borrowing.sign.signedPdf')} />
        {sig.certificate_file_id && (
          <FileButton id={sig.certificate_file_id} label={t('borrowing.sign.certificate')} />
        )}
      </div>
    ),
  );
  add(
    sheet.approved_at,
    'approved',
    t('borrowing.timeline.approved'),
    sheet.status !== 'draft' && sheet.checkout_photo_ids.length > 0 && (
      <PhotoGallery fileIds={sheet.checkout_photo_ids} alt={t('borrowing.photos.checkoutAlt')} />
    ),
  );
  for (const r of sheet.returns ?? []) {
    const items = r.item_ids.map((id) => names.get(id) ?? id).join(', ');
    add(
      r.at,
      `return-${r.id}`,
      t('borrowing.timeline.returned', { items }),
      (r.condition_note || r.photo_ids.length > 0) && (
        <>
          {r.condition_note && <p>{r.condition_note}</p>}
          {r.photo_ids.length > 0 && (
            <PhotoGallery fileIds={r.photo_ids} alt={t('borrowing.photos.returnAlt')} />
          )}
        </>
      ),
    );
  }
  add(sheet.returned_at, 'closed', t('borrowing.timeline.closed'));
  add(sheet.cancelled_at, 'cancelled', t('borrowing.timeline.cancelled'));
  for (const kind of ['due_soon_at', 'overdue_at'] as const) {
    add(sheet.reminders?.[kind], kind, t(`borrowing.timeline.${kind}`));
  }
  entries.sort((a, b) => a.at.localeCompare(b.at));

  return <Timeline label={t('borrowing.timeline.title')} entries={entries} />;
}
