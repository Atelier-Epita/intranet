import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listTerms } from '../../api/members';
import type { Term } from '../../api/memberTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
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
  const columns: Column<Term>[] = [
    {
      id: 'year',
      header: t('members.terms.year'),
      isRowHeader: true,
      cell: (term) => `${term.year}–${term.year + 1}`,
    },
    {
      id: 'period',
      header: t('members.terms.period'),
      hideBelow: 'sm',
      cell: (term) =>
        t('members.terms.range', {
          from: formatDate(term.starts_at, i18n.language),
          to: formatDate(term.ends_at, i18n.language),
        }),
    },
    {
      id: 'status',
      header: t('members.fields.status'),
      cell: (term) => (
        <StatusBadge tone="brand">
          {statusLabel(statuses.data, term.status, i18n.language)}
        </StatusBadge>
      ),
    },
    {
      id: 'source',
      header: t('members.terms.source'),
      cell: (term) => t(`members.terms.sources.${term.source}`),
    },
  ];
  return (
    <DataTable
      label={t('members.tabs.memberships')}
      columns={columns}
      rows={query.data?.items}
      getRowId={(term) => term.id}
      isLoading={query.isPending}
      error={query.error}
      onRetry={() => query.refetch()}
      empty={<EmptyState compact title={t('members.terms.empty')} />}
      pagination={pager.props(query.data?.next_cursor)}
    />
  );
}
