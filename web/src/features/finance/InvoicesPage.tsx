import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import {
  type DocumentFilters,
  INVOICE_STATUSES,
  TRANSMISSION_STATES,
} from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { ToggleField } from '../../components/form/fields';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilters, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { invoiceColumns } from './columns';
import { DOC_FILTER_KEYS, DocFilters } from './DocFilters';
import { DocumentEditorModal } from './DocumentEditorModal';
import { DocumentListPage } from './DocumentListPage';
import { InvoicePanel } from './InvoicePanel';
import { financeKeys } from './queries';

/** Invoices and credit notes with search, status, site, customer, project, kind, overdue. */
export function InvoicesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const search = useUrlSearch();
  const [filters, setFilters] = useUrlFilters<DocumentFilters>(DOC_FILTER_KEYS);
  const sort = useUrlSort('-date');
  const list = usePagedList(
    financeKeys.list('invoices'),
    { ...filters, q: search.q, sort: sort.order },
    listInvoices,
  );
  return (
    <DocumentListPage
      kind="invoice"
      canCreate={can(Permissions.invoiceCreate)}
      filters={
        <DocFilters
          kind="invoice"
          statuses={INVOICE_STATUSES}
          search={search}
          value={filters}
          onChange={setFilters}
          count={list.query.data?.items.length}
        >
          <FilterSelect
            label={t('finance.invoices.kind')}
            value={filters.kind ?? ''}
            onChange={(kind) =>
              setFilters({ ...filters, kind: (kind || undefined) as DocumentFilters['kind'] })
            }
            options={[
              { id: 'invoice', label: t('finance.invoices.kinds.invoice') },
              { id: 'credit_note', label: t('finance.invoices.kinds.credit_note') },
            ]}
          />
          <FilterSelect
            label={t('finance.eInvoicing.title')}
            value={filters.transmission ?? ''}
            onChange={(state) =>
              setFilters({
                ...filters,
                transmission: (state || undefined) as DocumentFilters['transmission'],
              })
            }
            options={TRANSMISSION_STATES.map((id) => ({
              id,
              label: t(`finance.eInvoicing.states.${id}`),
            }))}
          />
          <div className="flex h-10 items-center sm:mb-0">
            <ToggleField
              label={t('finance.invoices.overdue')}
              checked={Boolean(filters.overdue)}
              onChange={(on) => setFilters({ ...filters, overdue: on || undefined })}
            />
          </div>
        </DocFilters>
      }
      columns={invoiceColumns(t, i18n.language)}
      list={{ ...list, ...sort.table }}
      panel={<InvoicePanel />}
      editor={(props) => <DocumentEditorModal kind="invoice" {...props} />}
    />
  );
}
