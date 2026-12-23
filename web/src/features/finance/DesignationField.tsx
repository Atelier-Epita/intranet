import { useQuery } from '@tanstack/react-query';
import { cx } from '@ui/utils/cx';
import { type KeyboardEvent, useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listProducts } from '../../api/sales';
import { formatMoney } from '../../lib/money';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { salesKeys } from '../sales/access';
import { type Article, articleName, articlesOf, catalogPrice } from '../sales/orderLines';
import { Cell } from './LineFields';

const MIN_CHARS = 2;
const SHOWN = 8;

export interface DesignationFieldProps {
  /** Line number, for the accessible name. */
  n: string;
  value: string;
  error?: string;
  onChange: (text: string) => void;
  /** An article, or a variant, was picked; omitted: a plain text field. */
  onPick?: (article: Article) => void;
}

/** Free description of a line, suggesting the articles of the catalogue as it is typed. */
export function DesignationField({ n, value, error, onChange, onPick }: DesignationFieldProps) {
  const { t, i18n } = useTranslation();
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const query = useDebouncedValue(value.trim(), 250);
  const canSearch = query === '' || query.length >= MIN_CHARS;
  const isOpen = open && onPick !== undefined;
  const found = useQuery({
    queryKey: [...salesKeys.products(), 'suggestions', query],
    queryFn: ({ signal }) => listProducts({ q: query, limit: SHOWN, active: 'true' }, signal),
    enabled: isOpen && canSearch,
    staleTime: 60_000,
    retry: false,
  });
  const articles = articlesOf(isOpen && canSearch ? (found.data?.items ?? []) : []);
  const shown = articles.length > 0;
  const optionId = (i: number) => `${listId}-${i}`;

  useEffect(() => {
    if (active < 0) return;
    document.getElementById(`${listId}-${active}`)?.scrollIntoView?.({ block: 'nearest' });
  }, [active, listId]);

  function close() {
    setOpen(false);
    setActive(-1);
  }

  function pick(article: Article) {
    onPick?.(article);
    close();
  }

  function onKeyDown(e: KeyboardEvent) {
    if (!shown) return;
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const step = e.key === 'ArrowDown' ? 1 : -1;
      setActive(
        (i) => (i < 0 && step < 0 ? articles.length : i + step + articles.length) % articles.length,
      );
    } else if (e.key === 'Enter' && articles[active]) {
      e.preventDefault();
      pick(articles[active]);
    } else if (e.key === 'Escape') {
      // Closes the suggestions, not the window.
      e.stopPropagation();
      close();
    }
  }

  return (
    <Cell field="description" line={n} error={error} className="relative flex-1">
      {(a) => (
        <>
          <textarea
            {...a}
            className={cx(a.className, 'h-auto min-h-10 py-2')}
            rows={2}
            maxLength={1000}
            value={value}
            placeholder={onPick && t('finance.lines.descriptionPlaceholder')}
            autoComplete="off"
            aria-autocomplete={onPick && 'list'}
            aria-controls={shown ? listId : undefined}
            aria-activedescendant={shown && active >= 0 ? optionId(active) : undefined}
            onFocus={() => value === '' && setOpen(true)}
            onBlur={close}
            onKeyDown={onKeyDown}
            onChange={(e) => {
              onChange(e.target.value);
              setOpen(true);
              setActive(-1);
            }}
          />
          <span role="status" className="sr-only">
            {shown && t('finance.lines.suggested', { count: articles.length })}
          </span>
          {shown && (
            <div
              id={listId}
              role="listbox"
              aria-label={t('finance.lines.suggestions')}
              className="absolute inset-x-0 top-full z-20 mt-1 max-h-72 overflow-y-auto rounded-lg bg-primary p-1 shadow-lg ring-1 ring-secondary_alt"
            >
              {articles.map(({ id, product: p, variant }, i) => (
                // biome-ignore lint/a11y/useKeyWithClickEvents: the text field handles the keys.
                <div
                  key={id}
                  id={optionId(i)}
                  role="option"
                  tabIndex={-1}
                  aria-selected={i === active}
                  className={cx(
                    'flex min-h-11 cursor-pointer items-center justify-between gap-3 rounded-md px-2.5 py-2 text-sm hover:bg-primary_hover',
                    i === active && 'bg-primary_hover',
                  )}
                  // Keeps the focus in the text field.
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => pick({ id, product: p, variant })}
                >
                  <span className="min-w-0">
                    <span className="block truncate font-medium text-primary">
                      {articleName(p, variant)}
                    </span>
                    <span className="block truncate text-tertiary text-xs">{variant || p.sku}</span>
                  </span>
                  <span className="shrink-0 text-secondary tabular-nums">
                    {formatMoney(catalogPrice(p, variant), i18n.language)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </>
      )}
    </Cell>
  );
}
