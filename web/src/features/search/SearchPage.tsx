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
import { toggle } from '../../lib/toggle';
import { usePagedList } from '../../lib/usePagedList';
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
  const { query, pagination } = usePagedList(
    ['search'],
    { q, types },
    ({ q, ...options }, signal) => search(q, signal, options),
    { limit: SEARCH_MAX_LIMIT, enabled: valid },
  );

  function submit(e: FormEvent) {
    e.preventDefault();
    void navigate({ href: resultsHref(draft, selected) });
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
                className="text-fg-quaternary pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2"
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
                className="bg-primary text-md text-primary ring-primary placeholder:text-placeholder focus:ring-brand h-11 w-full rounded-lg py-2 pr-3 pl-10 shadow-xs ring-1 outline-hidden ring-inset focus:ring-2"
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
                      'touch-target has-[:focus-visible]:outline-focus-ring relative inline-flex min-h-9 cursor-pointer items-center gap-2 rounded-full px-3 py-1 text-sm ring-1 ring-inset has-[:focus-visible]:outline-2',
                      on
                        ? 'bg-brand-solid font-semibold text-black ring-transparent'
                        : 'bg-primary text-secondary ring-primary hover:bg-primary_hover',
                    )}
                  >
                    <input
                      type="checkbox"
                      className="sr-only"
                      checked={on}
                      onChange={(e) => setSelected((s) => toggle(s, type, e.target.checked))}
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
                        className="outline-focus-ring hover:bg-primary_hover flex items-start gap-3 rounded-lg px-3 py-2.5 focus-visible:outline-2"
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
          {query.data && <Pagination {...pagination} className="border-secondary border-t px-3" />}
        </Card>
      )}
    </section>
  );
}
