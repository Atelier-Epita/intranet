import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listHistory } from '../../api/members';
import type { HistoryEntry } from '../../api/memberTypes';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys } from './queries';

function details(entry: HistoryEntry): string {
  return Object.entries(entry.data ?? {})
    .map(([k, v]) => [k, Array.isArray(v) ? v.join(', ') : v] as const)
    .filter(([, v]) => v !== null && v !== '' && typeof v !== 'object')
    .map(([k, v]) => `${k} : ${String(v)}`)
    .join(' · ');
}

/** Timeline (newest first) of a member. */
export function HistoryTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const pager = useCursorPagination(memberId);
  const query = useQuery({
    queryKey: [...memberKeys.sub(memberId, 'history'), pager.cursor],
    queryFn: ({ signal }) => listHistory(memberId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <QueryState query={query} lines={5}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('members.history.empty')}</p>
        ) : (
          <>
            <ol className="timeline">
              {page.items.map((entry) => (
                <li key={entry.id}>
                  <time dateTime={entry.at} className="muted">
                    {formatDateTime(entry.at, i18n.language)}
                  </time>
                  <br />
                  <strong>
                    {t(`members.history.kinds.${entry.kind}`, { defaultValue: entry.kind })}
                  </strong>
                  {details(entry) && <span className="muted"> — {details(entry)}</span>}
                </li>
              ))}
            </ol>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )
      }
    </QueryState>
  );
}
