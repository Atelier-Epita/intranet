import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { ArrowLeft, UserPlus01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPersons } from '../../api/borrowing';
import { PERSON_STATUSES, type Person, type PersonStatus } from '../../api/borrowingTypes';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { RouteModal } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { FilterSelect } from '../common/FilterSelect';
import { ExternalPersonForm } from './ExternalPersonForm';
import { PersonSlideout } from './PersonSlideout';
import { BorrowingOverlays, borrowingKeys } from './queries';

/** External borrowers (display names only; identity behind the audited endpoints). */
export function PersonsPage() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const panel = useRouteOverlay(BorrowingOverlays.person, { param: 'panel' });
  const createModal = useRouteOverlay(BorrowingOverlays.personCreate);
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState<PersonStatus | ''>('active');
  const debounced = useDebouncedValue(search.trim(), 300);
  const filters = { q: debounced.length >= 3 ? debounced : undefined, status: status || undefined };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...borrowingKeys.persons(), filters, pager.cursor],
    queryFn: ({ signal }) => listPersons({ ...filters, cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
  });

  return (
    <section aria-labelledby="persons-title" data-ui>
      <PageHeader
        titleId="persons-title"
        title={t('borrowing.persons.title')}
        eyebrow={
          <Link to="/app/borrowing" className="inline-flex items-center gap-1 hover:underline">
            <ArrowLeft className="size-4" aria-hidden="true" />
            {t('borrowing.title')}
          </Link>
        }
        actions={
          <Button size="md" iconLeading={UserPlus01} onPress={() => createModal.open()}>
            {t('borrowing.person.new')}
          </Button>
        }
      />
      <FilterBar
        search={{
          value: search,
          onChange: setSearch,
          count: query.data?.items.length,
          label: t('borrowing.borrower.searchPerson'),
          placeholder: t('borrowing.borrower.searchPersonPlaceholder'),
        }}
      >
        <FilterSelect
          label={t('borrowing.fields.status')}
          value={status}
          options={PERSON_STATUSES.map((s) => ({
            id: s,
            label: t(`borrowing.persons.statuses.${s}`),
          }))}
          onChange={(v) => setStatus(v as PersonStatus | '')}
        />
      </FilterBar>
      <DataTable<Person>
        label={t('borrowing.persons.title')}
        rows={query.data?.items}
        getRowId={(p) => p.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={<EmptyState compact title={t('borrowing.persons.empty')} />}
        onRowAction={(p) => panel.open({ id: p.id })}
        pagination={pager.props(query.data?.next_cursor)}
        columns={[
          {
            id: 'name',
            header: t('borrowing.persons.name'),
            isRowHeader: true,
            cell: (p) => p.display_name,
          },
          {
            id: 'status',
            header: t('borrowing.fields.status'),
            cell: (p) => (
              <StatusBadge tone={p.status === 'active' ? 'success' : 'gray'}>
                {t(`borrowing.persons.statuses.${p.status}`)}
              </StatusBadge>
            ),
          },
          {
            id: 'document',
            header: t('borrowing.person.documentType'),
            hideBelow: 'md',
            cell: (p) => t(`borrowing.person.documents.${p.document_type}`),
          },
          {
            id: 'sites',
            header: t('inventory.fields.site'),
            hideBelow: 'lg',
            cell: (p) => p.site_ids.join(', '),
          },
        ]}
      />
      <PersonSlideout />
      <RouteModal
        name={BorrowingOverlays.personCreate}
        title={t('borrowing.person.new')}
        size="lg"
        isDismissable={false}
      >
        {({ close }) => (
          <ExternalPersonForm
            onCreated={(p) => {
              void client.invalidateQueries({ queryKey: borrowingKeys.persons() });
              toast.success(t('borrowing.person.created', { name: p.display_name }));
              close();
            }}
          />
        )}
      </RouteModal>
    </section>
  );
}
