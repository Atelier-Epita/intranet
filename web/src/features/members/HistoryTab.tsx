import { useTranslation } from 'react-i18next';
import { listHistory } from '../../api/members';
import type { HistoryEntry } from '../../api/memberTypes';
import { QueryState } from '../../app/QueryState';
import { EmptyState } from '../../components/EmptyState';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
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
  const { query, pagination } = usePagedList(
    memberKeys.sub(memberId, 'history'),
    {},
    (page, signal) => listHistory(memberId, page, signal),
    { limit: null },
  );
  return (
    <QueryState query={query} lines={5}>
      {(page) =>
        page.items.length === 0 ? (
          <EmptyState compact title={t('members.history.empty')} />
        ) : (
          <>
            <ol className="border-secondary relative flex flex-col gap-4 border-l pl-5">
              {page.items.map((entry) => {
                const details = historyDetails(entry);
                return (
                  <li key={entry.id} className="relative">
                    <span
                      aria-hidden="true"
                      className="bg-brand-solid ring-bg-primary absolute top-1.5 -left-[1.6rem] size-2.5 rounded-full ring-4"
                    />
                    <p className="text-primary text-sm font-semibold">
                      {t(`members.history.kinds.${entry.kind}`, { defaultValue: entry.kind })}
                    </p>
                    <time dateTime={entry.at} className="text-tertiary text-xs">
                      {formatDateTime(entry.at, i18n.language)}
                    </time>
                    {details && <p className="text-tertiary mt-1 text-sm break-words">{details}</p>}
                  </li>
                );
              })}
            </ol>
            <Pagination {...pagination} />
          </>
        )
      }
    </QueryState>
  );
}
