import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { itemHistory } from '../../api/inventory';
import type { ItemHistoryEntry } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { inventoryKeys } from './queries';

function details(entry: ItemHistoryEntry): string {
  return Object.entries(entry.data ?? {})
    .map(([k, v]) => [k, Array.isArray(v) ? v.join(', ') : v] as const)
    .filter(([, v]) => v !== null && v !== undefined && v !== '' && typeof v !== 'object')
    .map(([k, v]) => `${k} : ${String(v)}`)
    .join(' · ');
}

/** Item timeline, newest first (edits, moves, status, borrowing, stock, maintenance, issues). */
export function ItemHistoryTab({ itemId }: { itemId: string }) {
  const { t, i18n } = useTranslation();
  const pager = useCursorPagination(itemId);
  const query = useQuery({
    queryKey: [...inventoryKeys.sub(itemId, 'history'), pager.cursor],
    queryFn: ({ signal }) => itemHistory(itemId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <QueryState query={query} lines={5}>
      {(page) =>
        page.items.length === 0 ? (
          <p className="muted">{t('inventory.history.empty')}</p>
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
                    {t(`inventory.history.kinds.${entry.kind}`, { defaultValue: entry.kind })}
                  </strong>{' '}
                  <span className="muted">({entry.type})</span>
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
