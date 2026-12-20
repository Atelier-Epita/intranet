import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../../../api/types';
import { AppModal } from '../../../components/overlay/AppModal';
import { formatDateTime } from '../../../lib/dates';
import { eventIdOf } from '../../site/publicEvent';

/** Details from the public response only; no authenticated event lookup is made. */
export default function PublicEventDialog({
  event,
  siteName,
  onClose,
}: {
  event: PublicEvent;
  siteName?: string;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation();
  if (event.busy) return null;
  return (
    <AppModal isOpen title={event.title} onOpenChange={(open) => !open && onClose()}>
      <div className="space-y-4">
        <p className="rounded-lg bg-blue-wash p-3 text-blue-ink text-sm">
          {formatDateTime(event.starts_at, i18n.language)} –{' '}
          {formatDateTime(event.ends_at, i18n.language)}
          {event.all_day && <> · {t('events.allDay')}</>}
        </p>
        <p className="font-medium">{[siteName, event.location].filter(Boolean).join(' · ')}</p>
        {event.description && <p className="whitespace-pre-wrap">{event.description}</p>}
        {event.external_guests_allowed && (
          <p className="font-medium text-sm text-teal-ink">{t('events.externalGuests')}</p>
        )}
        <Link
          to="/events/$eventId"
          params={{ eventId: eventIdOf(event.id) }}
          className="mr-6 inline-flex min-h-11 items-center font-bold underline underline-offset-4"
        >
          {t('events.openPage')}
        </Link>
        <Link
          to="/recruitment"
          className="inline-flex min-h-11 items-center font-bold underline underline-offset-4"
        >
          {t('site.joinFromEvent')}
        </Link>
      </div>
    </AppModal>
  );
}
