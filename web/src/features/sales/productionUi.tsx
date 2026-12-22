import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { ItemStatus, ProductionItem, TaskStatus } from '../../api/salesProductionTypes';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';

const ITEM_TONES: Record<ItemStatus, StatusTone> = {
  todo: 'gray',
  in_progress: 'blue',
  done: 'success',
  failed: 'error',
  cancelled: 'gray',
};

const TASK_TONES: Record<TaskStatus, StatusTone> = {
  todo: 'gray',
  in_progress: 'blue',
  done: 'success',
  skipped: 'warning',
  failed: 'error',
};

export function ItemStatusBadge({ status }: { status: ItemStatus }) {
  const { t } = useTranslation();
  return (
    <StatusBadge tone={ITEM_TONES[status]}>
      {t(`sales.production.itemStatuses.${status}`)}
    </StatusBadge>
  );
}

export function TaskStatusBadge({ status }: { status: TaskStatus }) {
  const { t } = useTranslation();
  return (
    <StatusBadge tone={TASK_TONES[status]}>
      {t(`sales.production.taskStatuses.${status}`)}
    </StatusBadge>
  );
}

export function ProgressBar({ percent, className }: { percent: number; className?: string }) {
  const { t } = useTranslation();
  return (
    <div
      role="progressbar"
      aria-label={t('sales.production.progressLabel')}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className={cx('h-2 overflow-hidden rounded-full bg-secondary', className)}
    >
      <div className="h-full bg-brand-solid" style={{ width: `${percent}%` }} />
    </div>
  );
}

/** "Hoodie 2/20" for a unit, the plain name for a group. */
export function itemTitle(item: ProductionItem): string {
  return item.index && item.count ? `${item.name} ${item.index}/${item.count}` : item.name;
}

/** Tasks done (or skipped) over total. */
export function taskCount(item: ProductionItem): string {
  const done = item.tasks.filter((x) => x.status === 'done' || x.status === 'skipped').length;
  return `${done}/${item.tasks.length}`;
}
