import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { FilterLines } from '@untitledui/icons';
import { type ReactNode, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NarrowSearch, type NarrowSearchProps } from './NarrowSearch';

export interface FilterBarProps {
  /** Narrow search filtering the list below (no results menu). */
  search?: NarrowSearchProps;
  /** Filter controls (SelectField, ToggleField, DateRangeField…), wrapped on small screens. */
  children?: ReactNode;
  /** Shown when at least one filter is active. */
  onReset?: () => void;
  /** Extra content aligned right (view switch, export…). */
  end?: ReactNode;
  className?: string;
}

/** List toolbar: narrow search + filters + reset, wrapping without overlap down to 360 px. */
export function FilterBar({ search, children, onReset, end, className }: FilterBarProps) {
  const { t } = useTranslation();
  // Phones: filters stay folded so the list itself shows on the first screen.
  const [open, setOpen] = useState(false);
  const id = useId();
  return (
    <section
      aria-label={t('ui.filters.label')}
      className={cx('mb-4 flex flex-wrap items-end gap-3', className)}
      data-ui
    >
      {search && <NarrowSearch {...search} />}
      {children && (
        <Button
          color="secondary"
          size="md"
          className="sm:hidden"
          iconLeading={FilterLines}
          aria-expanded={open}
          aria-controls={id}
          onPress={() => setOpen((value) => !value)}
        >
          {t('ui.filters.toggle')}
        </Button>
      )}
      {children && (
        <div
          id={id}
          className={cx(
            'flex min-w-0 flex-wrap items-end gap-3 [&>*]:w-full sm:[&>*]:w-48',
            !open && 'max-sm:hidden',
          )}
        >
          {children}
        </div>
      )}
      {onReset && (
        <Button color="link-gray" size="sm" iconLeading={FilterLines} onPress={onReset}>
          {t('ui.filters.reset')}
        </Button>
      )}
      {end && <div className="ml-auto flex flex-wrap items-center gap-2">{end}</div>}
    </section>
  );
}
