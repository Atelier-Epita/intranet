import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import { type DocumentFilters, INVOICE_STATUSES, type Invoice } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { SelectField, ToggleField } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { Permissions } from '../../lib/permissions';
import { invoiceColumns } from './columns';
import { DocFilters } from './DocFilters';
import { DocumentEditorModal } from './DocumentEditorModal';
import { InvoicePanel } from './InvoicePanel';
import { NEW, useEditorModal, useFinancePanel } from './overlays';
import { financeKeys } from './queries';
import { ALL } from './ui';
import { usePagedList } from './usePagedList';

/** Invoices and credit notes with search, status, site, customer, project, kind, overdue. */
export function InvoicesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const panel = useFinancePanel('invoice');
  const editor = useEditorModal('invoice-edit');
  const [filters, setFilters] = useState<DocumentFilters>({});
  const { query, pagination } = usePagedList(financeKeys.list('invoices'), filters, listInvoices);
  return (
    <section aria-labelledby="invoices-title" data-ui>
      <PageHeader
        titleId="invoices-title"
        title={t('finance.sections.invoices')}
        actions={
          can(Permissions.invoiceCreate) && (
            <Button iconLeading={Plus} size="md" onPress={() => editor.open({ doc: NEW })}>
              {t('finance.invoices.new')}
            </Button>
          )
        }
      />
      <DocFilters
        kind="invoice"
        statuses={INVOICE_STATUSES}
        value={filters}
        onChange={setFilters}
        count={query.data?.items.length}
      >
        <SelectField
          label={t('finance.invoices.kind')}
          value={filters.kind ?? ALL}
          onChange={(k) =>
            setFilters({ ...filters, kind: k === ALL ? undefined : (k as Invoice['kind']) })
          }
          options={[
            { id: ALL, label: t('finance.all') },
            { id: 'invoice', label: t('finance.invoices.kinds.invoice') },
            { id: 'credit_note', label: t('finance.invoices.kinds.credit_note') },
          ]}
        />
        <div className="flex h-10 items-center sm:mb-0">
          <ToggleField
            label={t('finance.invoices.overdue')}
            checked={Boolean(filters.overdue)}
            onChange={(on) => setFilters({ ...filters, overdue: on || undefined })}
          />
        </div>
      </DocFilters>
      <DataTable
        label={t('finance.sections.invoices')}
        columns={invoiceColumns(t, i18n.language)}
        rows={query.data?.items}
        getRowId={(inv) => inv.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.invoices.empty')} />}
        onRowAction={(inv) => panel.open({ id: inv.id })}
        pagination={pagination}
      />
      <InvoicePanel />
      {editor.isOpen && editor.id && (
        <DocumentEditorModal
          key={editor.id}
          kind="invoice"
          id={editor.id === NEW ? undefined : editor.id}
          onClose={editor.close}
          onCreated={(doc) =>
            panel.open({ id: doc.id, modal: undefined, doc: undefined }, { replace: true })
          }
        />
      )}
    </section>
  );
}
