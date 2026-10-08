import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { StockLine } from '../../api/deviceTypes';
import { StatusBadge } from '../../components/StatusBadge';
import { statusTone } from './queries';

export type BadgeKind = 'device' | 'job' | 'print' | 'stock';

/** Translated status badge of a device, job, print or stock movement. */
export function DeviceStatusBadge({ kind, status }: { kind: BadgeKind; status: string }) {
  const { t } = useTranslation();
  return (
    <StatusBadge tone={statusTone(status)}>
      {t(`devices.statuses.${kind}.${status}` as 'devices.statuses.device.online', {
        defaultValue: status,
      })}
    </StatusBadge>
  );
}

/** Translated device kind. */
export function KindLabel({ kind }: { kind: string }) {
  const { t } = useTranslation();
  return <>{t(`devices.kinds.${kind}` as 'devices.kinds.other', { defaultValue: kind })}</>;
}

/** State of a stock movement posted to the inventory. */
export function StockState({ line }: { line: StockLine }) {
  const { t } = useTranslation();
  return (
    <span className="inline-flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-tertiary">
      <span>{t('devices.stock.line', { quantity: line.quantity, unit: line.unit ?? '' })}</span>
      <DeviceStatusBadge kind="stock" status={line.status} />
      {line.error && (
        <span>
          {t(`devices.stock.errors.${line.error}` as 'devices.stock.errors.invalid', {
            defaultValue: line.error,
          })}
        </span>
      )}
    </span>
  );
}

/** Label / value row of a description list (stacked on phones). */
export function InfoRow({ label, children }: { label: ReactNode; children: ReactNode }) {
  return (
    <div className="grid gap-1 py-3 sm:grid-cols-[11rem_minmax(0,1fr)] sm:gap-4">
      <dt className="font-medium text-sm text-tertiary">{label}</dt>
      <dd className="min-w-0 break-words text-primary text-sm">{children}</dd>
    </div>
  );
}

/** Heading of a panel section with optional actions on the right. */
export function SectionTitle({
  id,
  title,
  children,
}: {
  id: string;
  title: string;
  children?: ReactNode;
}) {
  return (
    <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
      <h3 id={id} className="font-semibold text-md text-primary">
        {title}
      </h3>
      {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
    </div>
  );
}
