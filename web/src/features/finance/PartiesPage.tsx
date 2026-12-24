import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteParty, listParties } from '../../api/finance';
import { PARTY_KINDS, type Party, type PartyKind, type PartyRole } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { PARTY_PERMS } from './access';
import { NEW } from './overlays';
import { PartyFormModal } from './PartyFormModal';
import { financeKeys } from './queries';

/** Customers or suppliers: search (name, SIREN, SIRET, account code), kind filter, pagination. */
export function PartiesPage({ party: role }: { party: PartyRole }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const dialog = useActionDialog();
  const modal = useRouteOverlay('party');
  const search = useUrlSearch();
  const [kind, setKind] = useUrlFilter('kind');
  const sort = useUrlSort('-created');
  const { query, pagination } = usePagedList(
    financeKeys.list(role),
    { q: search.q, kind: kind as PartyKind, sort: sort.order },
    (f, signal) => listParties(role, f, signal),
  );
  const perms = PARTY_PERMS[role];

  const columns: Column<Party>[] = [
    {
      id: 'name',
      header: t('finance.parties.fields.name'),
      isRowHeader: true,
      cell: (p) => <span className="block max-w-[max(10rem,30cqi)] truncate">{p.name}</span>,
    },
    {
      id: 'kind',
      sortable: true,
      header: t('finance.parties.fields.kind'),
      cell: (p) => t(`finance.parties.kinds.${p.kind}`),
    },
    {
      id: 'siret',
      header: t('finance.parties.fields.siret'),
      hideBelow: 'md',
      cell: (p) => p.siret ?? '—',
    },
    {
      id: 'emails',
      header: t('finance.parties.emailsShort'),
      hideBelow: 'lg',
      cell: (p) => p.emails?.join(', ') || '—',
    },
    {
      id: 'account',
      sortable: true,
      header: t('finance.parties.account'),
      hideBelow: 'sm',
      cell: (p) => <code className="text-xs">{p.account_code ?? ''}</code>,
    },
  ];

  const actions = (p: Party): RowAction[] => [
    {
      id: 'open',
      label: can(perms.update) ? t('common.edit') : t('finance.open'),
      onAction: () => modal.open({ id: p.id }),
    },
    ...(can(perms.delete)
      ? [
          {
            id: 'delete',
            label: t('common.delete'),
            destructive: true,
            onAction: () =>
              dialog.askDelete({
                title: t('finance.parties.deleteConfirm', { name: p.name }),
                run: () => deleteParty(role, p.id),
                invalidate: ['finance', role],
              }),
          },
        ]
      : []),
  ];

  return (
    <section aria-labelledby="parties-title" data-ui>
      <PageHeader
        titleId="parties-title"
        title={t(`finance.sections.${role}`)}
        actions={
          can(perms.create) && (
            <Button iconLeading={Plus} size="md" onPress={() => modal.open({ id: NEW })}>
              {t(`finance.parties.${role}.new`)}
            </Button>
          )
        }
      />
      <FilterBar
        search={{
          value: search.text,
          onChange: search.setText,
          label: t('finance.parties.search'),
          placeholder: t('finance.parties.searchPlaceholder'),
          count: query.data?.items.length,
        }}
        onReset={
          search.text || kind
            ? () => {
                search.setText('');
                setKind('');
              }
            : undefined
        }
      >
        <FilterSelect
          label={t('finance.parties.fields.kind')}
          value={kind}
          onChange={setKind}
          options={PARTY_KINDS.map((k) => ({ id: k, label: t(`finance.parties.kinds.${k}`) }))}
        />
      </FilterBar>
      <DataTable
        label={t(`finance.sections.${role}`)}
        columns={columns}
        query={query}
        getRowId={(p) => p.id}
        empty={<EmptyState compact title={t('finance.parties.empty')} />}
        onRowAction={(p) => modal.open({ id: p.id })}
        rowActions={actions}
        pagination={pagination}
        {...sort.table}
      />
      {dialog.element}
      {modal.isOpen && modal.id && (
        <PartyFormModal
          key={modal.id}
          role={role}
          id={modal.id === NEW ? undefined : modal.id}
          onClose={modal.close}
        />
      )}
    </section>
  );
}
