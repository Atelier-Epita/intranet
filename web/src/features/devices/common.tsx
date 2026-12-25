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
    <span className="text-tertiary inline-flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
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
