import { useNavigate } from '@tanstack/react-router';
import { type KeyboardEvent, useId, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { SEARCH_MIN_CHARS, search } from '../api/search';
import { ResultLabel } from '../features/search/ResultLabel';
import { groupResults, resultsHref, typeLabelKey } from '../features/search/results';
import { useDebouncedSearch } from '../lib/useDebouncedSearch';
import styles from './SearchBar.module.css';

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
    <search className={styles.search}>
      <label htmlFor={id} className="visually-hidden">
        {t('search.label')}
      </label>
      <input
        id={id}
        type="search"
        role="combobox"
        className={styles.input}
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
      <div className={styles.panel} hidden={!expanded}>
        <div id={listId} role="listbox" aria-label={t('search.results')} className={styles.list}>
          {groups.map((g) => (
            // biome-ignore lint/a11y/useSemanticElements: an option group of a listbox (fieldset is for form controls).
            <div key={g.type} role="group" aria-labelledby={`${listId}-${g.type}`}>
              <div role="presentation" id={`${listId}-${g.type}`} className={styles.group}>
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
                  className={styles.option}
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
              className={`${styles.option} ${styles.seeAll}`}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => select(seeAll)}
            >
              {t('search.seeAll')}
            </div>
          )}
        </div>
        <p className={styles.status} role="status">
          {expanded && loading && t('search.loading')}
          {expanded && !loading && error ? t('search.error') : null}
          {expanded && !loading && !error && results.length === 0 ? t('search.noResults') : null}
        </p>
      </div>
    </search>
  );
}
