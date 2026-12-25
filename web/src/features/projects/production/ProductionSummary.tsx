import { Link } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { ItemStatus, ProjectProduction } from '../../../api/projectProductionTypes';
import { useSession } from '../../../app/SessionContext';
import { ProgressBar } from '../../../components/ProgressBar';
import { StatusBadge } from '../../../components/StatusBadge';
import { formatDate } from '../../../lib/dates';
import { Permissions as P } from '../../../lib/permissions';

/** Items of the lines, options apart. */
function sums({ lines }: ProjectProduction) {
  const sum = (option: boolean) =>
    lines
      .filter((l) => (l.kind === 'option') === option)
      .reduce((n, { counts }) => ({ total: n.total + counts.total, done: n.done + counts.done }), {
        total: 0,
        done: 0,
      });
  return { pieces: sum(false), options: sum(true) };
}

const TILES = [
  ['todo', 'gray'],
  ['in_progress', 'blue'],
  ['waiting', 'warning'],
  ['failed', 'error'],
  ['done', 'success'],
] as const;

export interface ProductionSummaryProps {
  data: ProjectProduction;
  /** Status the list is filtered on. */
  status: ItemStatus | '';
  onStatus: (status: ItemStatus | '') => void;
}

/** Where the production stands: order, completion, and the counts that filter the list. */
export function ProductionSummary({ data, status, onStatus }: ProductionSummaryProps) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const { order, progress, late } = data;
  const { pieces, options } = sums(data);
  const { blocked = 0, open_tasks: openTasks = 0 } = data;
  const figures = [
    pieces.total > 0 && t('projects.production.summary.pieces', pieces),
    options.total > 0 && t('projects.production.summary.options', options),
    options.total > 0 &&
      t('projects.production.summary.units', { done: progress.units_done, total: progress.units }),
  ].filter(Boolean);
  const count = (key: ItemStatus) => progress.statuses[key] ?? 0;
  return (
    <section
      aria-label={t('projects.production.summary.title')}
      className="@container flex flex-col gap-4"
    >
      <div className="flex flex-col gap-2">
        <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1">
          <p className="text-display-xs text-primary font-semibold tabular-nums">
            {progress.percent} %
          </p>
          {figures.map((f) => (
            <p key={String(f)} className="text-secondary text-sm tabular-nums">
              {f}
            </p>
          ))}
        </div>
        <ProgressBar percent={progress.percent} label={t('projects.production.summary.progress')} />
        {order && (
          <p className="text-tertiary flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
            {can(P.salesOrderRead) ? (
              <Link
                to="/app/sales/orders"
                search={{ panel: 'order', id: order.id }}
                className="text-brand-secondary font-medium underline-offset-4 hover:underline"
              >
                {t('projects.production.summary.order', { number: order.number })}
              </Link>
            ) : (
              <span>{t('projects.production.summary.order', { number: order.number })}</span>
            )}
            {order.delivery_date && (
              <span>
                {t('projects.production.summary.delivery', {
                  date: formatDate(order.delivery_date, i18n.language),
                })}
              </span>
            )}
            {late && (
              <StatusBadge tone="error">{t('projects.production.summary.late')}</StatusBadge>
            )}
          </p>
        )}
        {blocked + openTasks > 0 && (
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm font-medium">
            {blocked > 0 && (
              <p className="text-error-primary">
                {t('projects.production.summary.blocked', { count: blocked })}
              </p>
            )}
            {openTasks > 0 && (
              <p className="text-warning-primary">
                {t('projects.production.summary.openTasks', { count: openTasks })}
              </p>
            )}
            {progress.percent === 100 && (
              <p className="text-tertiary w-full font-normal">
                {t('projects.production.summary.notReady')}
              </p>
            )}
          </div>
        )}
      </div>
      <fieldset className="grid grid-cols-2 gap-2 @lg:grid-cols-5">
        <legend className="sr-only">{t('projects.production.summary.filter')}</legend>
        {TILES.map(([key, tone]) => (
          <button
            key={key}
            type="button"
            aria-pressed={status === key}
            disabled={count(key) === 0 && status !== key}
            onClick={() => onStatus(status === key ? '' : key)}
            className={cx(
              'atelier-stat outline-focus-ring ring-secondary hover:ring-primary flex min-h-14 cursor-pointer items-center justify-between gap-x-3 rounded-lg px-3 py-2 text-left ring-1 ring-inset focus-visible:outline-2 disabled:cursor-default disabled:opacity-60 @lg:flex-col @lg:items-start',
              status === key && 'ring-brand ring-2',
            )}
            data-tone={tone}
          >
            <span className="text-tertiary text-sm">
              {t(`projects.production.statuses.${key}`)}
            </span>
            <span className="text-primary text-lg font-semibold tabular-nums">{count(key)}</span>
          </button>
        ))}
      </fieldset>
    </section>
  );
}
