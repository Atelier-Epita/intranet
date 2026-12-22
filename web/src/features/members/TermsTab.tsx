import { useTranslation } from 'react-i18next';
import { listTerms } from '../../api/members';
import type { Term } from '../../api/memberTypes';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { usePagedList } from '../../lib/usePagedList';
import { memberKeys, useStatusLabel } from './queries';

/** Yearly membership terms (adhésions), renewed automatically. */
export function TermsTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const statusLabel = useStatusLabel();
  const list = usePagedList(
    memberKeys.sub(memberId, 'terms'),
    {},
    (page, signal) => listTerms(memberId, page, signal),
    { limit: null },
  );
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
      cell: (term) => <StatusBadge tone="brand">{statusLabel(term.status)}</StatusBadge>,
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
      {...list}
      getRowId={(term) => term.id}
      empty={<EmptyState compact title={t('members.terms.empty')} />}
    />
  );
}
