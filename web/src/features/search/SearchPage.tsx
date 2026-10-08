import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { type FormEvent, type MouseEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  SEARCH_MAX_LIMIT,
  SEARCH_MIN_CHARS,
  SEARCH_TYPES,
  type SearchType,
  search,
} from '../../api/search';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { ResultLabel } from './ResultLabel';
import { resultsHref, typeIcon } from './results';
import styles from './Search.module.css';

export interface SearchPageProps {
  q: string;
  types: SearchType[];
}

/** Plain left clicks navigate in the app; modified clicks keep the browser behaviour. */
function inApp(e: MouseEvent) {
  return e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;
}

/** Full search results: type filters and cursor pagination, best matches first. */
export function SearchPage({ q, types }: SearchPageProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [draft, setDraft] = useState(q);
  const [selected, setSelected] = useState<SearchType[]>(types);
  const valid = q.trim().length >= SEARCH_MIN_CHARS;
  const pager = useCursorPagination(`${q}|${types.join(',')}`);
  const query = useQuery({
    queryKey: ['search', q, types, pager.cursor],
    queryFn: ({ signal }) =>
      search(q, signal, { types, limit: SEARCH_MAX_LIMIT, cursor: pager.cursor }),
    enabled: valid,
    placeholderData: keepPreviousData,
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    void navigate({ href: resultsHref(draft, selected) });
  }

  function toggle(type: SearchType, on: boolean) {
    setSelected((s) => (on ? [...s, type] : s.filter((x) => x !== type)));
  }

  return (
    <section aria-labelledby="search-title">
      <div className="page-header">
        <h1 id="search-title">{t('search.page.title')}</h1>
      </div>
      <search>
        <form className={styles.form} onSubmit={submit}>
          <label htmlFor="search-q" className="visually-hidden">
            {t('search.label')}
          </label>
          <input
            id="search-q"
            type="search"
            value={draft}
            minLength={SEARCH_MIN_CHARS}
            maxLength={200}
            placeholder={t('search.placeholder')}
            onChange={(e) => setDraft(e.target.value)}
          />
          <button type="submit" className="button">
            {t('search.page.submit')}
          </button>
          <fieldset className={styles.filters}>
            <legend className="visually-hidden">{t('search.page.types')}</legend>
            {SEARCH_TYPES.map((type) => (
              <label key={type} className="choice">
                <input
                  type="checkbox"
                  checked={selected.includes(type)}
                  onChange={(e) => toggle(type, e.target.checked)}
                />{' '}
                <span aria-hidden="true">{typeIcon(type)}</span> {t(`search.types.${type}`)}
              </label>
            ))}
          </fieldset>
        </form>
      </search>
      {!valid ? (
        <p className="muted">{t('search.page.tooShort', { count: SEARCH_MIN_CHARS })}</p>
      ) : (
        <QueryState query={query} lines={6}>
          {(page) =>
            page.items.length === 0 ? (
              <p className="muted">{t('search.noResults')}</p>
            ) : (
              <ul className={styles.list} aria-label={t('search.results')}>
                {page.items.map((item) => (
                  <li key={`${item.type}-${item.id}`}>
                    <a
                      href={item.url}
                      className={styles.result}
                      onClick={(e) => {
                        if (!inApp(e)) return;
                        e.preventDefault();
                        void navigate({ href: item.url });
                      }}
                    >
                      <ResultLabel item={item} showType />
                    </a>
                  </li>
                ))}
              </ul>
            )
          }
        </QueryState>
      )}
      {valid && query.data && <Pagination {...pager.props(query.data.next_cursor)} />}
    </section>
  );
}
