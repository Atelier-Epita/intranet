import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { SearchLg, SearchMd } from '@untitledui/icons';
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
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { PageHeader } from '../../components/PageHeader';
import { Pagination } from '../../components/Pagination';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { ResultLabel } from './ResultLabel';
import { resultsHref, typeIcon } from './results';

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
    <section aria-labelledby="search-title" data-ui>
      <PageHeader titleId="search-title" title={t('search.page.title')} />
      <search className="mb-6">
        <form onSubmit={submit} className="flex flex-col gap-4">
          <div className="flex flex-wrap gap-3">
            <label htmlFor="search-q" className="sr-only">
              {t('search.label')}
            </label>
            <div className="relative min-w-0 flex-1 basis-64">
              <SearchMd
                className="pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2 text-fg-quaternary"
                aria-hidden="true"
              />
              <input
                id="search-q"
                type="search"
                value={draft}
                minLength={SEARCH_MIN_CHARS}
                maxLength={200}
                placeholder={t('search.placeholder')}
                onChange={(e) => setDraft(e.target.value)}
                className="h-11 w-full rounded-lg bg-primary py-2 pr-3 pl-10 text-md text-primary shadow-xs outline-hidden ring-1 ring-primary ring-inset placeholder:text-placeholder focus:ring-2 focus:ring-brand"
              />
            </div>
            <Button type="submit" size="lg" iconLeading={SearchLg}>
              {t('search.page.submit')}
            </Button>
          </div>
          <fieldset>
            <legend className="sr-only">{t('search.page.types')}</legend>
            <div className="flex flex-wrap gap-2">
              {SEARCH_TYPES.map((type) => {
                const on = selected.includes(type);
                return (
                  <label
                    key={type}
                    className={cx(
                      'inline-flex min-h-9 cursor-pointer items-center gap-2 rounded-full px-3 py-1 text-sm ring-1 ring-inset has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-focus-ring',
                      on
                        ? 'bg-brand-solid font-semibold text-black ring-transparent'
                        : 'bg-primary text-secondary ring-primary hover:bg-primary_hover',
                    )}
                  >
                    <input
                      type="checkbox"
                      className="sr-only"
                      checked={on}
                      onChange={(e) => toggle(type, e.target.checked)}
                    />
                    <span aria-hidden="true">{typeIcon(type)}</span>
                    {t(`search.types.${type}`)}
                  </label>
                );
              })}
            </div>
          </fieldset>
        </form>
      </search>
      {!valid ? (
        <Card>
          <EmptyState
            compact
            icon={SearchLg}
            title={t('search.page.tooShort', { count: SEARCH_MIN_CHARS })}
          />
        </Card>
      ) : (
        <Card bodyClassName="p-2 sm:p-2" aria-label={t('search.results')}>
          <QueryState query={query} lines={6}>
            {(page) =>
              page.items.length === 0 ? (
                <EmptyState compact icon={SearchLg} title={t('search.noResults')} />
              ) : (
                <ul className="flex flex-col" aria-label={t('search.results')}>
                  {page.items.map((item) => (
                    <li key={`${item.type}-${item.id}`}>
                      <a
                        href={item.url}
                        className="flex items-start gap-3 rounded-lg px-3 py-2.5 outline-focus-ring hover:bg-primary_hover focus-visible:outline-2"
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
          {query.data && (
            <Pagination
              {...pager.props(query.data.next_cursor)}
              className="border-secondary border-t px-3"
            />
          )}
        </Card>
      )}
    </section>
  );
}
