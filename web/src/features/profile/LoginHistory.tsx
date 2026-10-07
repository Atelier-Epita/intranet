import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listMyLogins } from '../../api/authz';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { authzKeys } from '../authz/queries';

/** The caller's login history, newest first. */
export function LoginHistory() {
  const { t, i18n } = useTranslation();
  const pager = useCursorPagination();
  const query = useQuery({
    queryKey: [...authzKeys.myLogins, pager.cursor],
    queryFn: ({ signal }) => listMyLogins({ cursor: pager.cursor, limit: 20 }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section className="section" aria-labelledby="logins-title">
      <h2 id="logins-title">{t('profile.logins.title')}</h2>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('profile.logins.empty')}</p>
          ) : (
            <>
              <div className="table-wrap">
                <table className="table">
                  <thead>
                    <tr>
                      <th scope="col">{t('profile.logins.time')}</th>
                      <th scope="col">{t('profile.logins.outcome')}</th>
                      <th scope="col">{t('profile.logins.ip')}</th>
                      <th scope="col">{t('profile.logins.device')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {page.items.map((l) => (
                      <tr key={l.id}>
                        <td>{formatDateTime(l.time, i18n.language)}</td>
                        <td>
                          <span
                            className={l.outcome === 'success' ? 'badge' : 'badge badge-danger'}
                          >
                            {t(`profile.logins.outcomes.${l.outcome}`)}
                          </span>
                        </td>
                        <td>{l.ip || '—'}</td>
                        <td>{l.user_agent || '—'}</td>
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
    </section>
  );
}
