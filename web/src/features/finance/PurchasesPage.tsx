import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPurchases } from '../../api/financeOps';
import { PURCHASE_STATUSES, type PurchaseStatus } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { Permissions } from '../../lib/permissions';
import { purchaseColumns } from './columns';
import { useSearchFilter } from './DocFilters';
import { NEW, useEditorModal, useFinancePanel } from './overlays';
import { PurchaseFormModal } from './PurchaseFormModal';
import { PurchasePanel } from './PurchasePanel';
import { financeKeys } from './queries';
import { Segmented } from './Segmented';
import { ALL, SiteField } from './ui';
import { usePagedList } from './usePagedList';

type Scope = 'mine' | 'queue' | 'all';

/** Purchases: my requests, approval queue (approvers) and every visible purchase. */
export function PurchasesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const panel = useFinancePanel('purchase');
  const editor = useEditorModal('purchase-edit');
  const approver = can(Permissions.purchaseApprove);
  const scopes: Scope[] = [
    'mine',
    ...(approver ? (['queue'] as const) : []),
    ...(can(Permissions.purchaseRead) || approver ? (['all'] as const) : []),
  ];
  const [scope, setScope] = useState<Scope>(approver ? 'queue' : 'mine');
  const [status, setStatus] = useState<PurchaseStatus | ''>('');
  const [site, setSite] = useState('');
  const [q, setQ] = useState<string | undefined>();
  const search = useSearchFilter(setQ);
  const filters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'queue' ? 'requested' : status || undefined,
    site: site || undefined,
    q,
  };
  const { query, pagination } = usePagedList(financeKeys.list('purchases'), filters, listPurchases);
  return (
    <section aria-labelledby="purchases-title" data-ui>
      <PageHeader
        titleId="purchases-title"
        title={t('finance.sections.purchases')}
        actions={
          <>
            {scopes.length > 1 && (
              <Segmented
                legend={t('finance.purchases.scope')}
                options={scopes.map((s) => ({ key: s, label: t(`finance.purchases.scopes.${s}`) }))}
                value={scope}
                onChange={setScope}
              />
            )}
            {can(Permissions.purchaseRequest) && (
              <Button iconLeading={Plus} size="md" onPress={() => editor.open({ doc: NEW })}>
                {t('finance.purchases.new')}
              </Button>
            )}
          </>
        }
      />
      <FilterBar
        search={{
          value: search.text,
          onChange: search.setText,
          label: t('finance.search'),
          placeholder: t('finance.searchPurchases'),
          count: query.data?.items.length,
        }}
        onReset={
          status || site || search.text
            ? () => {
                setStatus('');
                setSite('');
                search.setText('');
              }
            : undefined
        }
      >
        {scope !== 'queue' && (
          <SelectField
            label={t('finance.fields.status')}
            value={status || ALL}
            onChange={(s) => setStatus(s === ALL ? '' : (s as PurchaseStatus))}
            options={[
              { id: ALL, label: t('finance.all') },
              ...PURCHASE_STATUSES.map((s) => ({
                id: s,
                label: t(`finance.statuses.purchase.${s}`),
              })),
            ]}
          />
        )}
        <SiteField value={site} onChange={setSite} withAll />
      </FilterBar>
      <DataTable
        label={t('finance.sections.purchases')}
        columns={purchaseColumns(t, i18n.language)}
        rows={query.data?.items}
        getRowId={(p) => p.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.purchases.empty')} />}
        onRowAction={(p) => panel.open({ id: p.id })}
        pagination={pagination}
      />
      <PurchasePanel />
      {editor.isOpen && editor.id && (
        <PurchaseFormModal
          key={editor.id}
          id={editor.id === NEW ? undefined : editor.id}
          onClose={editor.close}
          onCreated={(p) =>
            panel.open({ id: p.id, modal: undefined, doc: undefined }, { replace: true })
          }
        />
      )}
    </section>
  );
}
