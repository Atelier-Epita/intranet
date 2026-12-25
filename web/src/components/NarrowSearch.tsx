import { cx } from '@ui/utils/cx';
import { SearchMd } from '@untitledui/icons';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';

export interface NarrowSearchProps {
  value: string;
  onChange: (value: string) => void;
  /** Number of items currently shown, announced to screen readers. */
  count?: number;
  label?: string;
  placeholder?: string;
  className?: string;
}

/** Search field filtering the list rendered below it in place (no results menu). */
export function NarrowSearch({
  value,
  onChange,
  count,
  label,
  placeholder,
  className,
}: NarrowSearchProps) {
  const { t } = useTranslation();
  const id = useId();
  return (
    <search
      className={cx(
        'flex w-full min-w-0 flex-wrap items-center gap-x-3 gap-y-1 sm:w-auto',
        className,
      )}
      data-ui
    >
      <label htmlFor={id} className="sr-only">
        {label ?? t('narrowSearch.label')}
      </label>
      <div className="relative w-full min-w-0 sm:w-72">
        <SearchMd
          className="text-fg-quaternary pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2"
          aria-hidden="true"
        />
        <input
          id={id}
          type="search"
          className="bg-primary text-md text-primary ring-primary placeholder:text-placeholder focus:ring-brand h-10 w-full rounded-lg py-2 pr-3 pl-10 shadow-xs ring-1 outline-hidden ring-inset focus:ring-2 sm:text-sm pointer-coarse:h-11"
          value={value}
          placeholder={placeholder ?? t('narrowSearch.placeholder')}
          autoComplete="off"
          onChange={(e) => onChange(e.target.value)}
        />
      </div>
      {count !== undefined && (
        <output className="text-tertiary text-sm" htmlFor={id} aria-live="polite">
          {t('narrowSearch.count', { count })}
        </output>
      )}
    </search>
  );
}

/** Case and accent insensitive match used to filter lists client-side. */
export function matchesQuery(text: string, query: string): boolean {
  const normalize = (s: string) =>
    s
      .normalize('NFD')
      .replace(/\p{Diacritic}/gu, '')
      .toLowerCase();
  return normalize(text).includes(normalize(query.trim()));
}
