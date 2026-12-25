import { Checkbox } from '@ui/base/checkbox/checkbox';
import { cx } from '@ui/utils/cx';
import { Attachment01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { StatusBadge } from '../../../components/StatusBadge';
import { fileCount, isLive, itemTitle, optionProgress, textsOf } from './items';
import { useProductionState } from './ProductionContext';
import { StatusControl } from './StatusMenu';

export interface ItemRowProps {
  item: ProductionItem;
  /** Item an option goes on, when the row is not under it. */
  host?: ProductionItem;
  /** Listed out of its place in the order: an option says what it is. */
  isLoose?: boolean;
  /** Replaced or cancelled. */
  past: boolean;
  selectable?: boolean;
  canChange: boolean;
}

/**
 * Row of a unit, option or group: what it is, what to apply, and its status. The status goes under
 * the name when room is short.
 */
export function ItemRow({ item, host, isLoose, past, selectable, canChange }: ItemRowProps) {
  const { t } = useTranslation();
  const { selected, select } = useProductionState();
  const options = optionProgress(item);
  const texts = textsOf(item);
  const files = fileCount(item);
  const title = itemTitle(item);
  const waiting = item.status === 'waiting' ? item.waiting_note : undefined;
  return (
    <div
      className={cx('flex min-w-0 flex-1 items-start gap-2 py-1.5 @lg:gap-3', past && 'opacity-60')}
    >
      {selectable && isLive(item) && (
        <Checkbox
          slot={null}
          size="md"
          aria-label={t('projects.production.selectItem', { name: `${title} ${item.code}` })}
          isSelected={selected.has(item.id)}
          onChange={(on) => select([item], on)}
          className="touch-target mt-2 shrink-0"
        />
      )}
      <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-0.5">
        <div className="min-w-0 flex-1 basis-40">
          <p className={cx('text-primary text-sm font-medium break-words', past && 'line-through')}>
            {title}
          </p>
          <p className="text-tertiary flex flex-wrap items-center gap-x-2 text-xs">
            <code>{item.code}</code>
            {isLoose && item.kind === 'option' && <span>{t('projects.production.option')}</span>}
            {host && (
              <span>
                {t('projects.production.onHost', { name: itemTitle(host), code: host.code })}
              </span>
            )}
            {Object.keys(item.attributes).length > 0 && (
              <span>{Object.values(item.attributes).join(' · ')}</span>
            )}
            {options.total > 0 && (
              <span className="tabular-nums">{t('projects.production.optionsDone', options)}</span>
            )}
            {(item.children?.length ?? 0) > 0 && (
              <span>{t('projects.production.units', { count: item.children?.length ?? 0 })}</span>
            )}
            {files > 0 && (
              <span className="flex items-center gap-0.5">
                <Attachment01 className="size-3.5" aria-hidden="true" />
                {t('projects.production.files', { count: files })}
              </span>
            )}
          </p>
          {item.surplus && (
            <StatusBadge tone="warning" dot={false}>
              {t('projects.production.surplus.label')}
            </StatusBadge>
          )}
          {texts && <p className="text-secondary line-clamp-2 text-sm break-words">« {texts} »</p>}
          {waiting && (
            <p className="text-warning-primary line-clamp-2 text-sm break-words">{waiting}</p>
          )}
          {item.failure_reason && (
            <p className="text-error-primary line-clamp-2 text-sm break-words">
              {item.failure_reason}
            </p>
          )}
        </div>
        <StatusControl item={item} canChange={canChange} />
      </div>
    </div>
  );
}
