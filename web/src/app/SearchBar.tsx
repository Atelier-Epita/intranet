import { useNavigate } from '@tanstack/react-router';
import { type KeyboardEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { search } from '../api/search';
import type { SearchResult } from '../api/types';
import { useDebouncedSearch } from '../lib/useDebouncedSearch';
import styles from './SearchBar.module.css';

const MIN_CHARS = 2;

const fetchResults = (q: string, signal: AbortSignal) =>
  search(q, signal).then((page) => page.items);

/** Global fuzzy search (combobox) with a results menu under the field. */
export function SearchBar() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const id = useId();
  const listId = `${id}-results`;
  const [query, setQuery] = useState('');
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const { results, loading, error } = useDebouncedSearch(query, fetchResults, {
    minLength: MIN_CHARS,
  });
  const expanded = open && query.trim().length >= MIN_CHARS;

  function select(item: SearchResult) {
    setOpen(false);
    setQuery('');
    void navigate({ href: item.url });
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      setOpen(true);
      if (results.length === 0) return;
      const step = e.key === 'ArrowDown' ? 1 : -1;
      setActive((i) => (i + step + results.length) % results.length);
    } else if (e.key === 'Enter' && expanded) {
      const item = results[active];
      if (item) {
        e.preventDefault();
        select(item);
      }
    } else if (e.key === 'Escape') {
      setOpen(false);
      setActive(-1);
    }
  }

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
        aria-activedescendant={expanded && active >= 0 ? `${listId}-${active}` : undefined}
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
          {results.map((item, i) => (
            // biome-ignore lint/a11y/useKeyWithClickEvents: keyboard handled by the combobox input (aria-activedescendant).
            <div
              key={`${item.type}-${item.id}`}
              id={`${listId}-${i}`}
              role="option"
              tabIndex={-1}
              aria-selected={i === active}
              className={styles.option}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => select(item)}
            >
              <span className={styles.title}>{item.title}</span>
              {item.subtitle && <span className={styles.subtitle}>{item.subtitle}</span>}
            </div>
          ))}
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
