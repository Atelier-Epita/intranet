import { useTranslation } from 'react-i18next';
import type { ItemStatus } from '../../api/inventoryTypes';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';

const TONES: Record<ItemStatus, StatusTone> = {
  available: 'success',
  borrowed: 'blue',
  in_maintenance: 'warning',
  out_of_service: 'error',
  lost: 'error',
};

/** Status pill of an item. */
export function ItemStatusBadge({ status }: { status: ItemStatus }) {
  const { t } = useTranslation();
  return <StatusBadge tone={TONES[status]}>{t(`inventory.statuses.${status}`)}</StatusBadge>;
}
