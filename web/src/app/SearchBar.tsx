import { useNavigate } from '@tanstack/react-router';
import { SearchLg } from '@untitledui/icons';
import { type KeyboardEvent, useEffect, useId, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { SEARCH_MIN_CHARS, search } from '../api/search';
import { ResultLabel } from '../features/search/ResultLabel';
import { groupResults, resultsHref, typeLabelKey } from '../features/search/results';
import { useDebouncedSearch } from '../lib/useDebouncedSearch';

const OPTION =
  'flex cursor-pointer items-start gap-2 border-transparent border-l-4 px-3 py-2 text-sm text-secondary hover:bg-primary_hover aria-selected:border-brand-500 aria-selected:bg-primary_hover';

/** Results shown under the bar; the full page lists more. */
const MENU_LIMIT = 10;

const fetchResults = (q: string, signal: AbortSignal) =>
  search(q, signal, { limit: MENU_LIMIT }).then((page) => page.items);

/**
 * Global fuzzy search (combobox): results grouped by type under the field, keyboard navigation
 * and a last option opening the full results page.
 */
export function SearchBar() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const id = useId();
  const listId = `${id}-results`;
  const inputRef = useRef<HTMLInputElement>(null);
  const [query, setQuery] = useState('');
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const { results, loading, error } = useDebouncedSearch(query, fetchResults, {
    minLength: SEARCH_MIN_CHARS,
  });
  const groups = useMemo(() => groupResults(results), [results]);
  const flat = useMemo(() => groups.flatMap((g) => g.results.map((r) => r.item)), [groups]);
  const expanded = open && query.trim().length >= SEARCH_MIN_CHARS;
  // The "see all" option follows the results.
  const seeAll = flat.length;
  const count = flat.length > 0 ? flat.length + 1 : 0;

  // Ctrl/Cmd+K focuses the bar from anywhere.
  useEffect(() => {
    const onShortcut = (e: globalThis.KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        inputRef.current?.focus();
        inputRef.current?.select();
      }
    };
    window.addEventListener('keydown', onShortcut);
    return () => window.removeEventListener('keydown', onShortcut);
  }, []);

  function go(href: string) {
    setOpen(false);
    setActive(-1);
    setQuery('');
    void navigate({ href });
  }

  function select(index: number) {
    const item = flat[index];
    go(item ? item.url : resultsHref(query));
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      setOpen(true);
      if (count === 0) return;
      const step = e.key === 'ArrowDown' ? 1 : -1;
      setActive((i) => (i < 0 && step < 0 ? count - 1 : (i + step + count) % count));
    } else if (e.key === 'Enter' && query.trim().length >= SEARCH_MIN_CHARS) {
      e.preventDefault();
      select(expanded && active >= 0 ? active : seeAll);
    } else if (e.key === 'Escape') {
      setOpen(false);
      setActive(-1);
    }
  }

  const optionId = (i: number) => `${listId}-${i}`;

  return (
    <search className="w-full max-w-3xl sm:relative">
      <label htmlFor={id} className="sr-only">
        {t('search.label')}
      </label>
      <div className="relative">
        <SearchLg
          className="pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2 text-fg-quaternary"
          aria-hidden="true"
        />
        <input
          id={id}
          ref={inputRef}
          type="search"
          role="combobox"
          className="h-10 pointer-coarse:h-11 w-full min-w-0 rounded-lg bg-primary py-2 pr-3 pl-10 text-md text-primary shadow-xs outline-hidden ring-1 ring-primary ring-inset placeholder:text-placeholder focus:ring-2 focus:ring-brand sm:text-sm"
          placeholder={t('search.placeholder')}
          autoComplete="off"
          aria-expanded={expanded}
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={expanded && active >= 0 ? optionId(active) : undefined}
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setOpen(true);
            setActive(-1);
          }}
          onFocus={() => setOpen(true)}
          onBlur={() => setOpen(false)}
          onKeyDown={onKeyDown}
        />
      </div>
      <div
        className="absolute inset-x-2 top-full z-40 max-h-[70dvh] overflow-y-auto rounded-xl bg-primary py-1 shadow-lg ring-1 ring-secondary sm:inset-x-0 sm:top-[calc(100%+0.375rem)]"
        hidden={!expanded}
      >
        <div id={listId} role="listbox" aria-label={t('search.results')}>
          {groups.map((g) => (
            // biome-ignore lint/a11y/useSemanticElements: an option group of a listbox (fieldset is for form controls).
            <div key={g.type} role="group" aria-labelledby={`${listId}-${g.type}`}>
              <div
                role="presentation"
                id={`${listId}-${g.type}`}
                className="px-3 pt-2 pb-1 font-semibold text-tertiary text-xs uppercase tracking-wide"
              >
                {t(typeLabelKey(g.type))}
              </div>
              {g.results.map(({ item, index }) => (
                // biome-ignore lint/a11y/useKeyWithClickEvents: keyboard handled by the combobox input (aria-activedescendant).
                <div
                  key={`${item.type}-${item.id}`}
                  id={optionId(index)}
                  role="option"
                  tabIndex={-1}
                  aria-selected={index === active}
                  className={OPTION}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => select(index)}
                >
                  <ResultLabel item={item} />
                </div>
              ))}
            </div>
          ))}
          {count > 0 && (
            // biome-ignore lint/a11y/useKeyWithClickEvents: keyboard handled by the combobox input (aria-activedescendant).
            <div
              id={optionId(seeAll)}
              role="option"
              tabIndex={-1}
              aria-selected={active === seeAll}
              className={`${OPTION} border-secondary border-t font-semibold text-brand-secondary`}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => select(seeAll)}
            >
              {t('search.seeAll')}
            </div>
          )}
        </div>
        <p className="px-3 text-sm text-tertiary empty:hidden [&:not(:empty)]:py-2" role="status">
          {expanded && loading && t('search.loading')}
          {expanded && !loading && error ? t('search.error') : null}
          {expanded && !loading && !error && results.length === 0 ? t('search.noResults') : null}
        </p>
      </div>
    </search>
  );
}
