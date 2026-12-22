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
          className="pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2 text-fg-quaternary"
          aria-hidden="true"
        />
        <input
          id={id}
          type="search"
          className="h-10 pointer-coarse:h-11 w-full rounded-lg bg-primary py-2 pr-3 pl-10 text-md text-primary shadow-xs outline-hidden ring-1 ring-primary ring-inset placeholder:text-placeholder focus:ring-2 focus:ring-brand sm:text-sm"
          value={value}
          placeholder={placeholder ?? t('narrowSearch.placeholder')}
          autoComplete="off"
          onChange={(e) => onChange(e.target.value)}
        />
      </div>
      {count !== undefined && (
        <output className="text-sm text-tertiary" htmlFor={id} aria-live="polite">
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
