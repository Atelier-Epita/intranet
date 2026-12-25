import { useTranslation } from 'react-i18next';
import type { SearchResult } from '../../api/types';
import { typeIcon, typeLabelKey } from './results';

/** Icon, title and subtitle of a search result (untitled results show a neutral label). */
export function ResultLabel({
  item,
  showType = false,
}: {
  item: SearchResult;
  showType?: boolean;
}) {
  const { t } = useTranslation();
  return (
    <>
      <span
        className="bg-secondary flex size-8 shrink-0 items-center justify-center rounded-lg text-base"
        aria-hidden="true"
      >
        {typeIcon(item.type)}
      </span>
      <span className="grid min-w-0">
        <span className="text-primary text-sm font-semibold break-words">
          {item.title || t('search.untitled')}
        </span>
        {(showType || item.subtitle) && (
          <span className="text-tertiary text-xs break-words">
            {showType && <span className="font-semibold">{t(typeLabelKey(item.type))}</span>}
            {showType && item.subtitle ? ' · ' : null}
            {item.subtitle}
          </span>
        )}
      </span>
    </>
  );
}
