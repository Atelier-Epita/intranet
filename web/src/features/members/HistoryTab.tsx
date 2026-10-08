import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listHistory } from '../../api/members';
import type { HistoryEntry } from '../../api/memberTypes';
import { QueryState } from '../../app/QueryState';
import { EmptyState } from '../../components/EmptyState';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys } from './queries';

/** Scalar details of a history entry, e.g. `status : board · year : 2026`. */
export function historyDetails(entry: HistoryEntry): string {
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
          <EmptyState compact title={t('members.history.empty')} />
        ) : (
          <>
            <ol className="relative flex flex-col gap-4 border-secondary border-l pl-5">
              {page.items.map((entry) => {
                const details = historyDetails(entry);
                return (
                  <li key={entry.id} className="relative">
                    <span
                      aria-hidden="true"
                      className="absolute top-1.5 -left-[1.6rem] size-2.5 rounded-full bg-brand-solid ring-4 ring-bg-primary"
                    />
                    <p className="font-semibold text-primary text-sm">
                      {t(`members.history.kinds.${entry.kind}`, { defaultValue: entry.kind })}
                    </p>
                    <time dateTime={entry.at} className="text-tertiary text-xs">
                      {formatDateTime(entry.at, i18n.language)}
                    </time>
                    {details && <p className="mt-1 break-words text-sm text-tertiary">{details}</p>}
                  </li>
                );
              })}
            </ol>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )
      }
    </QueryState>
  );
}
