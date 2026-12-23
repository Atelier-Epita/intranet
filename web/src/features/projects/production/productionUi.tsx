import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type {
  ItemStatus,
  LineCounts,
  ProductionItem,
  TaskStatus,
} from '../../../api/projectProductionTypes';
import { ProblemAlert } from '../../../app/ProblemAlert';
import { Notice } from '../../../components/Notice';
import { StatusBadge } from '../../../components/StatusBadge';
import { ITEM_TONES, TASK_TONES } from './items';
import { isImporting } from './useStatusChange';

/** Status of an item, with what it waits for. */
export function useStatusLabel() {
  const { t } = useTranslation();
  return (status: ItemStatus, reason?: ProductionItem['waiting_reason']) =>
    status === 'waiting' && reason
      ? t(`projects.production.waitingFor.${reason}`)
      : t(`projects.production.statuses.${status}`);
}

export function ItemStatusBadge({
  item,
}: {
  item: Pick<ProductionItem, 'status' | 'waiting_reason'>;
}) {
  const label = useStatusLabel();
  return (
    <StatusBadge tone={ITEM_TONES[item.status]}>
      {label(item.status, item.waiting_reason)}
    </StatusBadge>
  );
}

export function TaskStatusBadge({ status }: { status: TaskStatus }) {
  const { t } = useTranslation();
  return (
    <StatusBadge tone={TASK_TONES[status]}>
      {t(`projects.production.taskStatuses.${status}`)}
    </StatusBadge>
  );
}

const DOTS: Record<(typeof COUNTED)[number], string> = {
  failed: 'bg-error-solid',
  waiting: 'bg-warning-solid',
  todo: 'bg-quaternary ring-1 ring-primary',
  in_progress: 'bg-utility-blue-500',
  done: 'bg-success-solid',
};
const COUNTED = ['failed', 'waiting', 'todo', 'in_progress', 'done'] as const;

/** Items of a line by status: a dot and a number each, named on wide screens. */
export function StateCounts({ counts }: { counts: LineCounts }) {
  const { t } = useTranslation();
  return (
    <ul className="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-secondary text-xs">
      {COUNTED.filter((s) => counts[s] > 0).map((s) => (
        <li key={s} className="flex items-center gap-1.5 tabular-nums">
          <span className={cx('size-2 rounded-full', DOTS[s])} aria-hidden="true" />
          {counts[s]}
          <span className="@max-lg:sr-only lowercase">
            {t(`projects.production.statuses.${s}`)}
          </span>
        </li>
      ))}
    </ul>
  );
}

/** Problem of a change of the production; a running copy of the old items is no failure. */
export function ProductionProblem({ error }: { error: unknown }) {
  return isImporting(error) ? <ImportingNotice /> : <ProblemAlert error={error} />;
}

export function ImportingNotice() {
  const { t } = useTranslation();
  return (
    <Notice role="status">
      <p className="font-semibold">{t('projects.production.importing.title')}</p>
      <p>{t('projects.production.importing.body')}</p>
    </Notice>
  );
}
