import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPersons } from '../../api/borrowing';
import { PERSON_STATUSES, type PersonStatus } from '../../api/borrowingTypes';
import { QueryState } from '../../app/QueryState';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ExternalPersonForm } from './ExternalPersonForm';
import { borrowingKeys } from './queries';

/** External borrowers (display names only; identity behind the audited endpoints). */
export function PersonsPage() {
  const { t } = useTranslation();
  const id = useId();
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState<PersonStatus | ''>('actif');
  const debounced = useDebouncedValue(search.trim(), 300);
  const filters = { q: debounced.length >= 3 ? debounced : undefined, status: status || undefined };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...borrowingKeys.persons(), filters, pager.cursor],
    queryFn: ({ signal }) => listPersons({ ...filters, cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
  });

  return (
    <section aria-labelledby="persons-title">
      <div className="page-header">
        <h1 id="persons-title">{t('borrowing.persons.title')}</h1>
        <Link to="/app/emprunts">{t('borrowing.backToList')}</Link>
      </div>
      <div className="toolbar">
        <NarrowSearch
          value={search}
          onChange={setSearch}
          label={t('borrowing.borrower.searchPerson')}
          placeholder={t('borrowing.borrower.searchPersonPlaceholder')}
          count={query.data?.items.length}
        />
        <div className="field">
          <label htmlFor={`${id}-status`}>{t('borrowing.fields.status')}</label>
          <select
            id={`${id}-status`}
            className="input"
            value={status}
            onChange={(e) => setStatus(e.target.value as PersonStatus)}
          >
            <option value="">{t('inventory.filters.all')}</option>
            {PERSON_STATUSES.map((s) => (
              <option key={s} value={s}>
                {t(`borrowing.persons.statuses.${s}`)}
              </option>
            ))}
          </select>
        </div>
      </div>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('borrowing.persons.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((p) => (
                  <li key={p.id}>
                    <Link to="/app/emprunts/personnes/$personId" params={{ personId: p.id }}>
                      {p.display_name}
                    </Link>
                    <span className="badge">{t(`borrowing.persons.statuses.${p.status}`)}</span>
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
      <details className="filters-more section">
        <summary>{t('borrowing.person.new')}</summary>
        <ExternalPersonForm onCreated={() => query.refetch()} />
      </details>
    </section>
  );
}
