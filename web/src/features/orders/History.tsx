import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { OrderEvent } from '../../api/orderTypes';
import { useSession } from '../../app/SessionContext';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { MemberName } from '../projects/MemberName';
import { duration } from './shared';

/** A member's name, without showing an ID to those who may not read the directory. */
export function EventUser({ id }: { id: string }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  // Their own name rather than "you": the sentence is in the third person.
  if (id === me.id) return me.display_name;
  if (!can(Permissions.membersRead)) return t('orders.log.someone');
  return <MemberName id={id} />;
}

/** Entries of the progress log: who did what, when, in how long. */
export function EventList({
  events,
  label,
}: {
  events: OrderEvent[];
  /** What the entry is about (marking, garment). */
  label?: (event: OrderEvent) => string | undefined;
}) {
  const { t, i18n } = useTranslation();
  return (
    <ul className="divide-y divide-secondary">
      {events.map((e) => (
        <li key={e.id} className="py-2">
          <p className={cx('text-primary text-sm', e.void && 'line-through')}>
            <span className="font-semibold">
              <EventUser id={e.user_id} />
            </span>{' '}
            {t(`orders.log.${e.type}`)}
            {label?.(e) ? ` : ${label(e)}` : ''}
            {e.timed ? ` (${duration(e.minutes, t)})` : ''}
          </p>
          <p className="text-sm text-tertiary">
            {formatDateTime(e.at, i18n.language)}
            {e.void && `, ${t('orders.log.cancelled')}`}
          </p>
          {e.comment && <p className="break-words text-secondary text-sm">{e.comment}</p>}
        </li>
      ))}
    </ul>
  );
}
