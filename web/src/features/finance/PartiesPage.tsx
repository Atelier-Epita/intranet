import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteParty, listParties } from '../../api/finance';
import { PARTY_KINDS, type Party, type PartyKind, type PartyRole } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { PARTY_PERMS } from './access';
import { NEW } from './overlays';
import { PartyFormModal } from './PartyFormModal';
import { financeKeys } from './queries';
import { ALL } from './ui';
import { useActionDialog } from './useActionDialog';
import { usePagedList } from './usePagedList';

/** Customers or suppliers: search (name, SIREN, SIRET, account code), kind filter, pagination. */
export function PartiesPage({ party: role }: { party: PartyRole }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const modal = useRouteOverlay('party');
  const [search, setSearch] = useState('');
  const [kind, setKind] = useState<PartyKind | ''>('');
  const q = useDebouncedValue(search.trim(), 300);
  const filters = { q: q.length >= 2 ? q : undefined, kind: kind || undefined };
  const { query, pagination } = usePagedList(financeKeys.list(role), filters, (f, signal) =>
    listParties(role, f, signal),
  );
  const perms = PARTY_PERMS[role];

  const columns: Column<Party>[] = [
    {
      id: 'name',
      header: t('finance.parties.fields.name'),
      isRowHeader: true,
      cell: (p) => <span className="block max-w-40 truncate sm:max-w-72">{p.name}</span>,
    },
    {
      id: 'kind',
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
              dialog.ask({
                title: t('finance.parties.deleteConfirm', { name: p.name }),
                confirmLabel: t('common.delete'),
                destructive: true,
                success: t('finance.deleted'),
                run: async () => {
                  await deleteParty(role, p.id);
                  await client.invalidateQueries({ queryKey: ['finance', role] });
                },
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
          value: search,
          onChange: setSearch,
          label: t('finance.parties.search'),
          placeholder: t('finance.parties.searchPlaceholder'),
          count: query.data?.items.length,
        }}
        onReset={
          search || kind
            ? () => {
                setSearch('');
                setKind('');
              }
            : undefined
        }
      >
        <SelectField
          label={t('finance.parties.fields.kind')}
          value={kind || ALL}
          onChange={(k) => setKind(k === ALL ? '' : (k as PartyKind))}
          options={[
            { id: ALL, label: t('finance.all') },
            ...PARTY_KINDS.map((k) => ({ id: k, label: t(`finance.parties.kinds.${k}`) })),
          ]}
        />
      </FilterBar>
      <DataTable
        label={t(`finance.sections.${role}`)}
        columns={columns}
        rows={query.data?.items}
        getRowId={(p) => p.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.parties.empty')} />}
        onRowAction={(p) => modal.open({ id: p.id })}
        rowActions={actions}
        pagination={pagination}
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
