import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { itemHistory } from '../../api/inventory';
import type { ItemHistoryEntry } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { EmptyState } from '../../components/EmptyState';
import { Pagination } from '../../components/Pagination';
import { Timeline } from '../../components/Timeline';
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
          <EmptyState compact title={t('inventory.history.empty')} />
        ) : (
          <>
            <Timeline
              label={t('inventory.tabs.history')}
              entries={page.items.map((entry) => ({
                key: entry.id,
                at: entry.at,
                date: formatDateTime(entry.at, i18n.language),
                title: (
                  <>
                    {t(`inventory.history.kinds.${entry.kind}`, { defaultValue: entry.kind })}{' '}
                    <span className="font-normal text-tertiary">({entry.type})</span>
                  </>
                ),
                body: details(entry) ? <p className="break-words">{details(entry)}</p> : undefined,
              }))}
            />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )
      }
    </QueryState>
  );
}
