import { useTranslation } from 'react-i18next';
import type { LifecycleEvent, PlatformReason } from '../../api/financeTypes';
import { formatDateTime } from '../../lib/dates';
import { Callout } from './ui';

/** Label of a reason code, the code itself when it is unknown. */
function useReason() {
  const { t } = useTranslation();
  return (code: string) =>
    t(`finance.eInvoicing.reasons.${code}` as 'finance.eInvoicing.reasons.AUTRE', {
      defaultValue: code,
    });
}

/** Statuses exchanged about an invoice, oldest first. */
export function Lifecycle({ events }: { events: readonly LifecycleEvent[] }) {
  const { t, i18n } = useTranslation();
  const reason = useReason();
  if (events.length === 0) return null;
  return (
    <ol className="flex flex-col gap-2 text-sm">
      {events.map((e) => (
        <li key={`${e.code}-${e.at}`} className="flex flex-wrap gap-x-3">
          <span className="text-tertiary">{formatDateTime(e.at, i18n.language)}</span>
          <span className="font-medium text-primary">
            {t(`finance.eInvoicing.events.${e.code}` as 'finance.eInvoicing.events.205', {
              defaultValue: e.code,
            })}
          </span>
          {(e.reason || e.message) && (
            <span className="text-tertiary">
              {[e.reason && reason(e.reason), e.message].filter(Boolean).join(' · ')}
            </span>
          )}
        </li>
      ))}
    </ol>
  );
}

/** Why the platform rejected a message. */
export function PlatformReasons({
  title,
  reasons,
}: {
  title: string;
  reasons: readonly PlatformReason[];
}) {
  const reason = useReason();
  return (
    <Callout tone="error">
      <p>{title}</p>
      <ul className="list-disc pl-5">
        {reasons.map((r) => (
          <li key={`${r.code}-${r.message}`}>
            {[r.code && reason(r.code), r.message].filter(Boolean).join(' · ')}
          </li>
        ))}
      </ul>
    </Callout>
  );
}
