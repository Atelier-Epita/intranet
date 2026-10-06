import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listTerms } from '../../api/members';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys, statusLabel, useStatuses } from './queries';

/** Yearly membership terms (adhésions), renewed automatically. */
export function TermsTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const statuses = useStatuses();
  const pager = useCursorPagination(memberId);
  const query = useQuery({
    queryKey: [...memberKeys.sub(memberId, 'terms'), pager.cursor],
    queryFn: ({ signal }) => listTerms(memberId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <QueryState query={query}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('members.terms.empty')}</p>
        ) : (
          <>
            <div className="table-wrap">
              <table className="table">
                <thead>
                  <tr>
                    <th scope="col">{t('members.terms.year')}</th>
                    <th scope="col">{t('members.terms.period')}</th>
                    <th scope="col">{t('members.fields.status')}</th>
                    <th scope="col">{t('members.terms.source')}</th>
                  </tr>
                </thead>
                <tbody>
                  {page.items.map((term) => (
                    <tr key={term.id}>
                      <td>
                        {term.year}–{term.year + 1}
                      </td>
                      <td>
                        {t('members.terms.range', {
                          from: formatDate(term.starts_at, i18n.language),
                          to: formatDate(term.ends_at, i18n.language),
                        })}
                      </td>
                      <td>{statusLabel(statuses.data, term.status, i18n.language)}</td>
                      <td>{t(`members.terms.sources.${term.source}`)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )
      }
    </QueryState>
  );
}
