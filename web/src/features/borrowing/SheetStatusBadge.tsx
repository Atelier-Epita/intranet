import { useTranslation } from 'react-i18next';
import type { Sheet, SheetStatus } from '../../api/borrowingTypes';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';

const TONES: Record<SheetStatus, StatusTone> = {
  draft: 'gray',
  awaiting_signature: 'warning',
  pending_approval: 'brand',
  checked_out: 'blue',
  partially_returned: 'warning',
  returned: 'success',
  cancelled: 'gray',
};

/** Status pill of a sheet ("En retard" wins over the status). */
export function SheetStatusBadge({ sheet }: { sheet: Pick<Sheet, 'status' | 'overdue'> }) {
  const { t } = useTranslation();
  if (sheet.overdue) return <StatusBadge tone="error">{t('borrowing.overdue')}</StatusBadge>;
  return (
    <StatusBadge tone={TONES[sheet.status]}>{t(`borrowing.statuses.${sheet.status}`)}</StatusBadge>
  );
}
