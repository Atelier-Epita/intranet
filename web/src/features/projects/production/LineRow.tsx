import { useTranslation } from 'react-i18next';
import type { ProductionLine } from '../../../api/projectProductionTypes';
import { ProgressBar } from '../../../components/ProgressBar';
import { StatusBadge } from '../../../components/StatusBadge';
import { StateCounts } from './productionUi';

/** Row of a sold line: what was ordered, and where its items stand. */
export function LineRow({ line, isOption }: { line: ProductionLine; isOption: boolean }) {
  const { t } = useTranslation();
  const { counts } = line;
  const percent = counts.total > 0 ? Math.floor((counts.done * 100) / counts.total) : 0;
  // `details` already names the attributes.
  const details = line.details
    ? [line.details]
    : Object.values(line.attributes ?? {}).filter(Boolean);
  return (
    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-4 gap-y-1 py-1.5">
      <div className="min-w-0 flex-1 basis-40">
        <p className="flex flex-wrap items-center gap-x-2 font-semibold text-primary text-sm">
          <span className="min-w-0 break-words">
            <span className="tabular-nums">{line.quantity} ×</span> {line.name}
          </span>
          {isOption && <StatusBadge dot={false}>{t('projects.production.option')}</StatusBadge>}
        </p>
        {details.length > 0 && (
          <p className="line-clamp-2 break-words text-tertiary text-xs">{details.join(' · ')}</p>
        )}
      </div>
      {counts.total + counts.failed > 0 && (
        <div className="flex min-w-0 @lg:basis-72 basis-32 flex-col gap-1">
          <div className="flex items-center gap-2">
            <ProgressBar
              percent={percent}
              label={t('projects.production.lineProgress', { name: line.name })}
              className="h-1.5 flex-1"
            />
            <span className="text-secondary text-xs tabular-nums">
              {counts.done}/{counts.total}
            </span>
          </div>
          <StateCounts counts={counts} />
        </div>
      )}
    </div>
  );
}
